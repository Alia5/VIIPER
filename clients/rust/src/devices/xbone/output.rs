use crate::wire::DeviceOutput;

#[derive(Debug, Clone, Default)]
pub struct XboneOutput {
    pub left: u8,
    pub right: u8,
    pub left_trigger: u8,
    pub right_trigger: u8,
    pub duration: u8,
    pub delay: u8,
}

impl DeviceOutput for XboneOutput {
    fn from_bytes(buf: &[u8]) -> Result<Self, crate::error::ViiperError> {
        let mut offset = 0;
        if offset + std::mem::size_of::<u8>() > buf.len() {
            return Err(crate::error::ViiperError::UnexpectedResponse(
                "buffer too short".into()
            ));
        }
        let left = u8::from_le_bytes(
            buf[offset..offset + std::mem::size_of::<u8>()]
                .try_into()
                .unwrap()
        );
        offset += std::mem::size_of::<u8>();
        if offset + std::mem::size_of::<u8>() > buf.len() {
            return Err(crate::error::ViiperError::UnexpectedResponse(
                "buffer too short".into()
            ));
        }
        let right = u8::from_le_bytes(
            buf[offset..offset + std::mem::size_of::<u8>()]
                .try_into()
                .unwrap()
        );
        offset += std::mem::size_of::<u8>();
        if offset + std::mem::size_of::<u8>() > buf.len() {
            return Err(crate::error::ViiperError::UnexpectedResponse(
                "buffer too short".into()
            ));
        }
        let left_trigger = u8::from_le_bytes(
            buf[offset..offset + std::mem::size_of::<u8>()]
                .try_into()
                .unwrap()
        );
        offset += std::mem::size_of::<u8>();
        if offset + std::mem::size_of::<u8>() > buf.len() {
            return Err(crate::error::ViiperError::UnexpectedResponse(
                "buffer too short".into()
            ));
        }
        let right_trigger = u8::from_le_bytes(
            buf[offset..offset + std::mem::size_of::<u8>()]
                .try_into()
                .unwrap()
        );
        offset += std::mem::size_of::<u8>();
        if offset + std::mem::size_of::<u8>() > buf.len() {
            return Err(crate::error::ViiperError::UnexpectedResponse(
                "buffer too short".into()
            ));
        }
        let duration = u8::from_le_bytes(
            buf[offset..offset + std::mem::size_of::<u8>()]
                .try_into()
                .unwrap()
        );
        offset += std::mem::size_of::<u8>();
        if offset + std::mem::size_of::<u8>() > buf.len() {
            return Err(crate::error::ViiperError::UnexpectedResponse(
                "buffer too short".into()
            ));
        }
        let delay = u8::from_le_bytes(
            buf[offset..offset + std::mem::size_of::<u8>()]
                .try_into()
                .unwrap()
        );
        offset += std::mem::size_of::<u8>();
        let _ = offset; // Suppress unused warning for last field
        Ok(Self {
            left,
            right,
            left_trigger,
            right_trigger,
            duration,
            delay,
        })
    }
}
