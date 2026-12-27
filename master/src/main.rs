use master::{
    context::{Context, SlaveStatus},
    handlers::handle_udp_payload,
    sync::sync_statuses,
};
use prost::Message;
use proto::{
    codec::decode_payload,
    proto::{DiscoverRequest, Envelope},
};
use reqwest::Client;
use shared::{
    config::{get_api_key, get_master_port, get_server_url, get_slave_port},
    logger,
};
use std::{collections::HashMap, error::Error, sync::Arc, time::Duration};
use tokio::{
    net::UdpSocket,
    sync::RwLock,
    time::{MissedTickBehavior, interval},
};
use tracing::{debug, error, info, warn};

const PING_INTERVAL: Duration = Duration::from_secs(5);
const OFFLINE_TIMEOUT: Duration = Duration::from_secs(15);
const SYNC_INTERVAL: Duration = Duration::from_secs(60);
const HTTP_TIMEOUT: Duration = Duration::from_secs(10);

#[tokio::main]
async fn main() -> Result<(), Box<dyn Error + Send + Sync>> {
    let log_dir = logger::get_log_dir()?;
    let _guard = logger::init(log_dir)?;

    let master_port = get_master_port();
    let slave_port = get_slave_port();
    let api_key = get_api_key()?;
    let server_url = get_server_url();
    let sync_endpoint = format!("{server_url}/api/v1/devices/statuses");
    let master_addr = format!("0.0.0.0:{master_port}");
    let broadcast_addr = format!("255.255.255.255:{slave_port}");

    let http_client = Client::builder().timeout(HTTP_TIMEOUT).build()?;

    let ctx = Arc::new(Context {
        udp: UdpSocket::bind(&master_addr).await?,
        slaves: RwLock::new(HashMap::new()),
    });
    ctx.udp.set_broadcast(true)?;

    let ping_task = tokio::spawn({
        let ctx = Arc::clone(&ctx);

        async move {
            let message = Envelope::from(DiscoverRequest {}).encode_to_vec();
            let mut timer = interval(PING_INTERVAL);
            timer.set_missed_tick_behavior(MissedTickBehavior::Skip);

            loop {
                timer.tick().await;
                if let Err(error) = ctx.udp.send_to(&message, &broadcast_addr).await {
                    error!(%error, "failed to broadcast discovery request");
                }

                let clients: Vec<_> = ctx
                    .slaves
                    .read()
                    .await
                    .iter()
                    .map(|(device_id, client)| (device_id.clone(), Arc::clone(client)))
                    .collect();

                for (device_id, client) in clients {
                    let mut state = client.write().await;

                    if state.current_status != SlaveStatus::Offline
                        && state.last_heartbeat.elapsed() >= OFFLINE_TIMEOUT
                    {
                        state.current_status = SlaveStatus::Offline;
                        warn!(%device_id, addr = %state.addr, "no heartbeat, marking offline");
                    }
                }
            }
        }
    });

    let sync_task = tokio::spawn({
        let ctx = Arc::clone(&ctx);

        async move {
            let mut timer = interval(SYNC_INTERVAL);
            timer.set_missed_tick_behavior(MissedTickBehavior::Skip);

            loop {
                timer.tick().await;
                sync_statuses(&http_client, &sync_endpoint, &api_key, &ctx).await;
            }
        }
    });

    let udp_task = tokio::spawn({
        let ctx = Arc::clone(&ctx);

        async move {
            let Ok(local_addr) = ctx.udp.local_addr() else {
                error!("failed to get udp local address");
                return;
            };

            info!("listening udp {local_addr}");

            loop {
                let mut buf = [0u8; 1024];

                match ctx.udp.recv_from(&mut buf).await {
                    Ok((len, addr)) => {
                        let bytes = &buf[..len];

                        match decode_payload(bytes) {
                            Ok(payload) => handle_udp_payload(payload, addr, &ctx).await,
                            Err(error) => {
                                warn!(%addr, %error, "invalid message");
                                debug!(%addr, bytes = ?bytes.get(..16).unwrap_or(bytes), "invalid message bytes");
                            }
                        }
                    }
                    Err(error) => error!(%error, "failed receiving datagram"),
                }
            }
        }
    });

    tokio::select! {
        result = udp_task => result?,
        result = ping_task => result?,
        result = sync_task => result?,
    }

    Ok(())
}
