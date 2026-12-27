use crate::context::{Context, SlaveStatus};
use reqwest::Client;
use serde::Serialize;
use std::sync::Arc;
use tracing::{debug, error};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "lowercase")]
pub enum ApiDeviceStatus {
    Online,
    Offline,
}

impl From<ApiDeviceStatus> for SlaveStatus {
    fn from(status: ApiDeviceStatus) -> Self {
        match status {
            ApiDeviceStatus::Online => Self::Online,
            ApiDeviceStatus::Offline => Self::Offline,
        }
    }
}

#[derive(Debug, Clone, Serialize)]
pub struct DeviceStatusItem {
    pub device_id: String,
    pub status: ApiDeviceStatus,
}

#[derive(Debug, Serialize)]
struct SyncStatusesRequest<'a> {
    devices: &'a [DeviceStatusItem],
}

pub async fn build_snapshot(ctx: &Context) -> Vec<DeviceStatusItem> {
    let slaves: Vec<_> = ctx
        .slaves
        .read()
        .await
        .iter()
        .map(|(device_id, slave)| (device_id.clone(), Arc::clone(slave)))
        .collect();

    let mut snapshot = Vec::new();
    for (device_id, slave) in slaves {
        let state = slave.read().await;
        let status = match (state.current_status, state.synced_status) {
            (SlaveStatus::Online, _) => ApiDeviceStatus::Online,
            (SlaveStatus::Offline, synced) if synced != SlaveStatus::Offline => {
                ApiDeviceStatus::Offline
            }
            _ => continue,
        };
        snapshot.push(DeviceStatusItem { device_id, status });
    }

    snapshot
}

pub async fn sync_statuses(client: &Client, endpoint: &str, api_key: &str, ctx: &Context) {
    let snapshot = build_snapshot(ctx).await;
    if snapshot.is_empty() {
        return;
    }

    let response = match client
        .patch(endpoint)
        .bearer_auth(api_key)
        .json(&SyncStatusesRequest { devices: &snapshot })
        .send()
        .await
    {
        Ok(response) => response,
        Err(error) => {
            error!(%error, count = snapshot.len(), "failed to sync device statuses");
            return;
        }
    };

    if !response.status().is_success() {
        error!(
            status = %response.status(),
            count = snapshot.len(),
            "server rejected device statuses sync"
        );
        return;
    }

    debug!(count = snapshot.len(), "synced device statuses");

    let updates: Vec<_> = {
        let slaves = ctx.slaves.read().await;
        snapshot
            .into_iter()
            .filter_map(|item| {
                slaves
                    .get(&item.device_id)
                    .cloned()
                    .map(|slave| (slave, item.status))
            })
            .collect()
    };

    for (slave, sent_status) in updates {
        slave.write().await.synced_status = sent_status.into();
    }
}
