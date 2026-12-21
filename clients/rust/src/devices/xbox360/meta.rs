use std::collections::HashMap;


#[derive(Debug, Clone, Default, serde::Serialize, serde::Deserialize)]
pub struct Xbox360CreateOptions {
    #[serde(skip_serializing_if = "Option::is_none")]
	#[serde(rename = "subType")]
	pub sub_type: Option<u8>,
}

impl Xbox360CreateOptions {
    pub fn to_map(&self) -> HashMap<String, serde_json::Value> {
        match serde_json::to_value(self) {
            Ok(serde_json::Value::Object(obj)) => obj.into_iter().collect(),
            _ => HashMap::new(),
        }
    }

    pub fn from_map(map: &HashMap<String, serde_json::Value>) -> Result<Self, serde_json::Error> {
        let obj: serde_json::Map<String, serde_json::Value> = map.clone().into_iter().collect();
        serde_json::from_value(serde_json::Value::Object(obj))
    }
}


