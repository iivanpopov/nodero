use crate::context::{Context, Slave, SlaveStatus};
use proto::codec::decode_payload;
use proto::proto::envelope::Payload;
use shared::transport::{read_frame, write_frame};
use std::{net::SocketAddr, sync::Arc};
use tokio::{
    net::{TcpStream, tcp::OwnedReadHalf},
    sync::{
        RwLock,
        mpsc::{self, Receiver, WeakSender},
    },
    time::Instant,
};
use tracing::{Instrument, debug, error, info, instrument, warn};

#[instrument(skip_all, fields(%source_addr))]
pub async fn handle_udp_payload(payload: Payload, source_addr: SocketAddr, ctx: &Arc<Context>) {
    match payload {
        Payload::DiscoverResponse(response) => {
            if response.device_id.is_empty() {
                return;
            }

            debug!(device_id = %response.device_id, "heartbeat received");

            let existing = ctx.slaves.read().await.get(&response.device_id).cloned();
            if let Some(slave) = existing {
                update_existing_slave(slave, response.device_id, source_addr, ctx).await;
                return;
            }

            let mut slaves = ctx.slaves.write().await;
            if let Some(slave) = slaves.get(&response.device_id).cloned() {
                drop(slaves);
                update_existing_slave(slave, response.device_id, source_addr, ctx).await;
                return;
            }

            info!(device_id = %response.device_id, "discover response");

            let device_id = response.device_id;
            let (tx, rx) = mpsc::channel::<Vec<u8>>(8);
            let weak_tx = tx.downgrade();
            let slave = Arc::new(RwLock::new(Slave {
                addr: source_addr,
                tx: Some(tx),
                last_heartbeat: Instant::now(),
                current_status: SlaveStatus::Online,
                synced_status: SlaveStatus::Unknown,
            }));
            slaves.insert(device_id.clone(), Arc::clone(&slave));
            drop(slaves);
            spawn_device_connection(source_addr, device_id, slave, Arc::clone(ctx), rx, weak_tx);
        }
        Payload::DiscoverRequest(_) => warn!("unexpected DiscoverRequest"),
    }
}

async fn update_existing_slave(
    slave: Arc<RwLock<Slave>>,
    device_id: String,
    addr: SocketAddr,
    ctx: &Arc<Context>,
) {
    let mut state = slave.write().await;
    state.last_heartbeat = Instant::now();
    state.current_status = SlaveStatus::Online;
    state.addr = addr;

    if state.tx.is_none() {
        info!(%device_id, "reconnecting tcp");
        let (tx, rx) = mpsc::channel::<Vec<u8>>(8);
        let weak_tx = tx.downgrade();
        state.tx = Some(tx);
        drop(state);
        spawn_device_connection(addr, device_id, slave, Arc::clone(ctx), rx, weak_tx);
    }
}

#[instrument(name = "tcp_connection", skip_all, fields(%addr, %device_id))]
fn spawn_device_connection(
    addr: SocketAddr,
    device_id: String,
    slave: Arc<RwLock<Slave>>,
    ctx: Arc<Context>,
    mut rx: Receiver<Vec<u8>>,
    weak_tx: WeakSender<Vec<u8>>,
) {
    tokio::spawn(
        async move {
            match TcpStream::connect(addr).await {
                Ok(stream) => {
                    let (reader, mut writer) = stream.into_split();

                    let write = async {
                        while let Some(data) = rx.recv().await {
                            if let Err(error) = write_frame(&mut writer, &data).await {
                                error!(%error, "failed to write frame");
                                break;
                            }
                        }
                    };

                    tokio::select! {
                        () = read_tcp(reader, &device_id, &ctx) => {},
                        () = write => {},
                    }
                }
                Err(error) => error!(%error, "failed to connect via tcp"),
            }

            let mut state = slave.write().await;
            if state.tx.as_ref().is_some_and(|current| {
                weak_tx
                    .upgrade()
                    .is_some_and(|own| current.same_channel(&own))
            }) {
                state.tx = None;
            }
        }
        .in_current_span(),
    );
}

async fn read_tcp(mut reader: OwnedReadHalf, device_id: &str, ctx: &Arc<Context>) {
    loop {
        let frame = match read_frame(&mut reader).await {
            Ok(frame) => frame,
            Err(error) => {
                warn!(%error, "failed reading frame");
                return;
            }
        };

        match decode_payload(&frame) {
            Ok(payload) => handle_tcp_payload(payload, device_id, ctx).await,
            Err(error) => {
                warn!(%error, "invalid tcp message");
                debug!(bytes = ?frame.get(..16).unwrap_or(&frame), "invalid message bytes");
            }
        }
    }
}

async fn handle_tcp_payload(_payload: Payload, _device_id: &str, _ctx: &Arc<Context>) {
    warn!("unexpected payload");
}
