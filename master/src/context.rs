use std::{collections::HashMap, net::SocketAddr, sync::Arc};
use tokio::{
    net::UdpSocket,
    sync::{RwLock, mpsc::Sender},
    time::Instant,
};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum SlaveStatus {
    Unknown,
    Online,
    Offline,
}

pub struct Slave {
    pub addr: SocketAddr,
    pub tx: Option<Sender<Vec<u8>>>,
    pub last_heartbeat: Instant,
    pub current_status: SlaveStatus,
    pub synced_status: SlaveStatus,
}

pub struct Context {
    pub udp: UdpSocket,
    pub slaves: RwLock<HashMap<String, Arc<RwLock<Slave>>>>,
}
