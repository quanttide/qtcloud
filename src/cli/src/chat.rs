use std::env;
use std::fs;
use std::io::{Read, Write};
use std::path::{Path, PathBuf};

use serde_json::{json, Value};

use crate::core::exit;
use crate::CmdError;

pub struct ChatOptions {
    pub message: Vec<String>,
    pub tenant: Option<String>,
    pub workspace: Option<String>,
    pub project: Option<String>,
    pub conversation: Option<String>,
    pub new_conversation: bool,
    pub api_base: Option<String>,
    pub token: Option<String>,
    pub raw: bool,
    pub apply: bool,
    pub reset: bool,
}

struct Client {
    base: String,
    token: String,
    tenant: String,
    agent: ureq::Agent,
}

struct HttpFailure {
    status: Option<u16>,
    message: String,
}

impl HttpFailure {
    fn into_cmd(self) -> CmdError {
        let code = if self.status == Some(404) {
            exit::NOT_FOUND
        } else {
            exit::USAGE
        };
        CmdError {
            message: self.message,
            code,
        }
    }
}

impl Client {
    fn new(base: String, token: String, tenant: String) -> Self {
        let agent = ureq::AgentBuilder::new()
            .timeout_connect(std::time::Duration::from_secs(15))
            .build();
        Self {
            base,
            token,
            tenant,
            agent,
        }
    }

    fn url(&self, path: &str) -> String {
        format!("{}{}", self.base.trim_end_matches('/'), path)
    }

    fn request(&self, method: &str, path: &str) -> ureq::Request {
        let url = self.url(path);
        let mut req = match method {
            "GET" => self.agent.get(&url),
            "POST" => self.agent.post(&url),
            _ => unreachable!("unsupported method"),
        };
        req = req.set("Authorization", &format!("Bearer {}", self.token));
        if !self.tenant.is_empty() {
            req = req.set("X-Qtcloud-Tenant", &self.tenant);
        }
        req
    }

    fn json_call(
        &self,
        method: &str,
        path: &str,
        body: Option<&Value>,
    ) -> Result<Value, HttpFailure> {
        let req = self.request(method, path).set("Accept", "application/json");
        let result = match body {
            Some(value) => req
                .set("Content-Type", "application/json")
                .send_string(&value.to_string()),
            None if method == "POST" => req.send_string(""),
            None => req.call(),
        };
        match result {
            Ok(response) => {
                let text = response.into_string().map_err(|err| HttpFailure {
                    status: None,
                    message: format!("读取响应失败: {err}"),
                })?;
                if text.trim().is_empty() {
                    Ok(Value::Null)
                } else {
                    serde_json::from_str(&text).map_err(|err| HttpFailure {
                        status: None,
                        message: format!("响应不是合法 JSON: {err}"),
                    })
                }
            }
            Err(err) => Err(to_failure(err)),
        }
    }

    fn send_message(
        &self,
        conversation_id: &str,
        message: &str,
        project: Option<&str>,
        workspace: Option<&str>,
        raw: bool,
    ) -> Result<(), HttpFailure> {
        let mut body = json!({ "message": message });
        if let Some(workspace) = workspace {
            body["workspace"] = Value::String(workspace.to_string());
        } else if let Some(project) = project {
            body["project"] = Value::String(project.to_string());
        }
        let path = format!("/chat/{}/messages", encode_path(conversation_id));
        let resp = self
            .request("POST", &path)
            .set("Accept", "text/event-stream")
            .set("Content-Type", "application/json")
            .send_string(&body.to_string())
            .map_err(to_failure)?;
        let mut reader = resp.into_reader();
        let mut pending = String::new();
        let mut buf = [0u8; 4096];
        let stdout = std::io::stdout();
        let mut out = stdout.lock();
        loop {
            let n = reader.read(&mut buf).map_err(|err| HttpFailure {
                status: None,
                message: format!("读取消息流失败: {err}"),
            })?;
            if n == 0 {
                break;
            }
            pending.push_str(&String::from_utf8_lossy(&buf[..n]));
            pending = pending.replace("\r\n", "\n");
            while let Some(index) = pending.find("\n\n") {
                let block = pending[..index].to_string();
                pending.drain(..index + 2);
                handle_block(&block, raw, &mut out)?;
            }
        }
        if !pending.trim().is_empty() {
            handle_block(&pending, raw, &mut out)?;
        }
        if !raw {
            let _ = writeln!(out);
        }
        let _ = out.flush();
        Ok(())
    }

    fn fetch_changes(
        &self,
        conversation_id: &str,
        project: &str,
    ) -> Result<Vec<WorkspaceChange>, HttpFailure> {
        let path = format!(
            "/chat/{}/workspace/changes?project={}",
            encode_path(conversation_id),
            encode_query(project)
        );
        let value = self.json_call("GET", &path, None)?;
        parse_changes(value)
    }

    fn apply_changes(&self, conversation_id: &str, project: &str) -> Result<usize, HttpFailure> {
        let path = format!("/chat/{}/workspace/apply", encode_path(conversation_id));
        let value = self.json_call("POST", &path, Some(&json!({ "project": project })))?;
        Ok(value.get("applied").and_then(Value::as_u64).unwrap_or(0) as usize)
    }

    fn fetch_workspace_changes(
        &self,
        conversation_id: &str,
        workspace: &str,
    ) -> Result<Vec<WorkspaceChange>, HttpFailure> {
        let path = format!(
            "/chat/{}/workspace/changes?workspace={}",
            encode_path(conversation_id),
            encode_query(workspace)
        );
        let value = self.json_call("GET", &path, None)?;
        parse_changes(value)
    }

    fn apply_workspace_changes(
        &self,
        conversation_id: &str,
        workspace: &str,
    ) -> Result<usize, HttpFailure> {
        let path = format!("/chat/{}/workspace/apply", encode_path(conversation_id));
        let value = self.json_call("POST", &path, Some(&json!({ "workspace": workspace })))?;
        Ok(value.get("applied").and_then(Value::as_u64).unwrap_or(0) as usize)
    }
}

struct WorkspaceChange {
    action: String,
    category: String,
    resource: String,
}

fn parse_changes(value: Value) -> Result<Vec<WorkspaceChange>, HttpFailure> {
    let items = value
        .get("changes")
        .and_then(Value::as_array)
        .cloned()
        .unwrap_or_default();
    Ok(items
        .into_iter()
        .filter_map(|item| {
            Some(WorkspaceChange {
                action: item.get("action")?.as_str()?.to_string(),
                category: item.get("category")?.as_str()?.to_string(),
                resource: item.get("resource")?.as_str()?.to_string(),
            })
        })
        .collect())
}

fn to_failure(err: ureq::Error) -> HttpFailure {
    match err {
        ureq::Error::Status(status, response) => {
            let body = response.into_string().unwrap_or_default();
            HttpFailure {
                status: Some(status),
                message: error_message(&body, status),
            }
        }
        ureq::Error::Transport(transport) => HttpFailure {
            status: None,
            message: format!("请求失败: {transport}"),
        },
    }
}

fn error_message(body: &str, status: u16) -> String {
    if let Ok(value) = serde_json::from_str::<Value>(body) {
        if let Some(message) = value.pointer("/error/message").and_then(Value::as_str) {
            return message.to_string();
        }
        if let Some(message) = value.get("error_description").and_then(Value::as_str) {
            if !message.is_empty() {
                return message.to_string();
            }
        }
        if let Some(message) = value.get("error").and_then(Value::as_str) {
            if !message.is_empty() {
                return message.to_string();
            }
        }
        if let Some(message) = value.get("message").and_then(Value::as_str) {
            if !message.is_empty() {
                return message.to_string();
            }
        }
    }
    let trimmed = body.trim();
    if trimmed.is_empty() {
        format!("请求失败（HTTP {status}）")
    } else {
        format!("HTTP {status}: {trimmed}")
    }
}

fn handle_block(block: &str, raw: bool, out: &mut dyn Write) -> Result<(), HttpFailure> {
    let mut event = "message".to_string();
    let mut data_lines = Vec::new();
    for line in block.lines() {
        if line.is_empty() || line.starts_with(':') {
            continue;
        }
        if let Some(rest) = line.strip_prefix("event:") {
            event = rest.trim().to_string();
        } else if let Some(rest) = line.strip_prefix("data:") {
            data_lines.push(rest.trim_start().to_string());
        }
    }
    if data_lines.is_empty() {
        return Ok(());
    }
    let raw_data = data_lines.join("\n");
    if raw {
        let _ = writeln!(out, "event: {event}\ndata: {raw_data}");
        let _ = out.flush();
        return Ok(());
    }
    let parsed: Value = serde_json::from_str(&raw_data).unwrap_or(Value::String(raw_data));
    match event.as_str() {
        "token" => {
            if let Some(text) = text_field(&parsed) {
                if !text.is_empty() {
                    let _ = write!(out, "{text}");
                    let _ = out.flush();
                }
            }
        }
        "error" => {
            let message = message_field(&parsed).unwrap_or_else(|| "消息处理失败".to_string());
            return Err(HttpFailure {
                status: None,
                message,
            });
        }
        _ => {}
    }
    Ok(())
}

fn text_field(value: &Value) -> Option<String> {
    match value {
        Value::String(text) => Some(text.clone()),
        Value::Object(map) => {
            for key in ["text", "delta", "content"] {
                if let Some(text) = map.get(key).and_then(Value::as_str) {
                    return Some(text.to_string());
                }
            }
            None
        }
        _ => None,
    }
}

fn message_field(value: &Value) -> Option<String> {
    match value {
        Value::String(text) => Some(text.clone()),
        Value::Object(map) => {
            for key in ["message", "error", "text"] {
                if let Some(text) = map.get(key).and_then(Value::as_str) {
                    if !text.trim().is_empty() {
                        return Some(text.trim().to_string());
                    }
                }
            }
            None
        }
        _ => None,
    }
}

fn encode_path(value: &str) -> String {
    percent_encode(value)
}

fn encode_query(value: &str) -> String {
    percent_encode(value)
}

fn percent_encode(value: &str) -> String {
    let mut out = String::with_capacity(value.len());
    for byte in value.bytes() {
        if byte.is_ascii_alphanumeric() || matches!(byte, b'-' | b'_' | b'.' | b'~') {
            out.push(byte as char);
        } else {
            out.push_str(&format!("%{byte:02X}"));
        }
    }
    out
}

fn sanitize(value: &str) -> String {
    let out: String = value
        .chars()
        .map(|ch| {
            if ch.is_ascii_alphanumeric() || ch == '-' || ch == '_' {
                ch
            } else {
                '_'
            }
        })
        .collect();
    if out.is_empty() {
        "_".to_string()
    } else {
        out
    }
}

fn cache_path(tenant: &str) -> Option<PathBuf> {
    let root = env::var_os("XDG_CACHE_HOME")
        .map(PathBuf::from)
        .or_else(|| env::var_os("HOME").map(|home| PathBuf::from(home).join(".cache")))?;
    Some(
        root.join("qtcloud")
            .join(format!("chat-conversation-{}.json", sanitize(tenant))),
    )
}

fn load_cached(tenant: &str, base: &str) -> Option<String> {
    let path = cache_path(tenant)?;
    let raw = fs::read_to_string(path).ok()?;
    let value: Value = serde_json::from_str(&raw).ok()?;
    if value.get("base").and_then(Value::as_str) == Some(base) {
        value
            .get("conversation")
            .and_then(Value::as_str)
            .map(str::to_string)
    } else {
        None
    }
}

fn save_cached(tenant: &str, base: &str, conversation_id: &str) {
    let Some(path) = cache_path(tenant) else {
        return;
    };
    if let Some(parent) = path.parent() {
        let _ = fs::create_dir_all(parent);
    }
    let body = json!({ "base": base, "conversation": conversation_id });
    let _ = fs::write(path, body.to_string());
}

fn clear_cached(tenant: &str) {
    if let Some(path) = cache_path(tenant) {
        let _ = fs::remove_file(path);
    }
}

const DEFAULT_AUTH_BASE: &str = "https://api.quanttide.com/qtcloud-auth";

fn auth_base() -> String {
    env::var("QTCLOUD_AUTH_BASE_URL")
        .ok()
        .map(|value| value.trim().trim_end_matches('/').to_string())
        .filter(|value| !value.is_empty())
        .unwrap_or_else(|| DEFAULT_AUTH_BASE.to_string())
}

fn credentials_path() -> Option<PathBuf> {
    if let Some(custom) = env::var_os("QTCLOUD_CREDENTIALS") {
        if !custom.is_empty() {
            return Some(PathBuf::from(custom));
        }
    }
    env::var_os("HOME").map(|home| PathBuf::from(home).join(".config/quanttide/credentials.json"))
}

/// 读 qtcloud-auth 登录落盘的 PAT：凭据文件按身份云基址分节，取当前基址那条。
fn read_auth_token(path: &Path, base: &str) -> Option<String> {
    let raw = fs::read_to_string(path).ok()?;
    let value: Value = serde_json::from_str(&raw).ok()?;
    let with_slash = format!("{base}/");
    let entry = value.get(base).or_else(|| value.get(with_slash.as_str()))?;
    entry
        .get("token")
        .and_then(Value::as_str)
        .map(str::trim)
        .filter(|token| !token.is_empty())
        .map(str::to_string)
}

fn load_auth_token() -> Option<String> {
    let path = credentials_path()?;
    read_auth_token(&path, &auth_base())
}

fn non_empty(value: Option<String>) -> Option<String> {
    value
        .map(|value| value.trim().to_string())
        .filter(|value| !value.is_empty())
}

fn create_conversation(client: &Client) -> Result<String, HttpFailure> {
    let value = client.json_call("POST", "/chat", None)?;
    value
        .get("id")
        .and_then(Value::as_str)
        .filter(|id| !id.is_empty())
        .map(str::to_string)
        .ok_or_else(|| HttpFailure {
            status: None,
            message: "创建对话失败：响应缺少 id".to_string(),
        })
}

fn action_label(action: &str) -> &str {
    match action {
        "create" => "新增",
        "update" => "更新",
        "delete" => "删除",
        _ => action,
    }
}

struct Session<'a> {
    client: &'a Client,
    conversation_id: String,
    tenant: &'a str,
    base: &'a str,
    workspace: Option<&'a str>,
    project: Option<&'a str>,
    raw: bool,
    apply: bool,
    auto_recreate: bool,
}

impl Session<'_> {
    fn chat_round(&mut self, text: &str) -> Result<(), CmdError> {
        let client = self.client;
        let project = self.project;
        let workspace = self.workspace;
        let result =
            match client.send_message(&self.conversation_id, text, project, workspace, self.raw) {
                Ok(()) => Ok(()),
                Err(failure)
                    if self.auto_recreate
                        && failure.status == Some(404)
                        && (failure.message.contains("对话")
                            || failure.message.contains("Agent")) =>
                {
                    eprintln!("对话已过期，重新创建…");
                    clear_cached(self.tenant);
                    let id = create_conversation(client).map_err(HttpFailure::into_cmd)?;
                    save_cached(self.tenant, self.base, &id);
                    eprintln!("对话: {id}");
                    self.conversation_id = id;
                    client
                        .send_message(&self.conversation_id, text, project, workspace, self.raw)
                        .map_err(HttpFailure::into_cmd)
                }
                Err(failure) => Err(failure.into_cmd()),
            };
        result?;
        if let Some(workspace) = workspace {
            match client.fetch_workspace_changes(&self.conversation_id, workspace) {
                Ok(changes) => {
                    if !changes.is_empty() {
                        println!("待确认变更：");
                        for change in &changes {
                            println!(
                                "  {} {} / {}",
                                action_label(&change.action),
                                change.category,
                                change.resource
                            );
                        }
                        if self.apply {
                            match client.apply_workspace_changes(&self.conversation_id, workspace) {
                                Ok(count) => println!("已写回 {count} 项变更。"),
                                Err(failure) => eprintln!("写回失败: {}", failure.message),
                            }
                        }
                    }
                }
                Err(failure) => eprintln!("读取工作区变更失败: {}", failure.message),
            }
        } else if let Some(project) = project {
            match client.fetch_changes(&self.conversation_id, project) {
                Ok(changes) => {
                    if !changes.is_empty() {
                        println!("待确认变更：");
                        for change in &changes {
                            println!(
                                "  {} {} / {}",
                                action_label(&change.action),
                                change.category,
                                change.resource
                            );
                        }
                        if self.apply {
                            match client.apply_changes(&self.conversation_id, project) {
                                Ok(count) => println!("已写回 {count} 项变更。"),
                                Err(failure) => eprintln!("写回失败: {}", failure.message),
                            }
                        }
                    }
                }
                Err(failure) => eprintln!("读取工作区变更失败: {}", failure.message),
            }
        }
        Ok(())
    }
}

pub fn run(options: ChatOptions) -> Result<(), CmdError> {
    let token = non_empty(options.token)
        .or_else(|| non_empty(env::var("QTCLOUD_TOKEN").ok()))
        .or_else(|| non_empty(env::var("QTCLOUD_ADMIN_TOKEN").ok()))
        .or_else(load_auth_token)
        .unwrap_or_default();
    if token.is_empty() {
        return Err(CmdError::usage(
            "缺少访问令牌：用 --token、QTCLOUD_TOKEN 或 QTCLOUD_ADMIN_TOKEN 提供，或先执行 qtcloud-auth login"
                .to_string(),
        ));
    }
    let base = options
        .api_base
        .or_else(|| env::var("QTCLOUD_API_BASE").ok())
        .unwrap_or_else(|| "https://api.quanttide.com/qtcloud".to_string())
        .trim()
        .trim_end_matches('/')
        .to_string();
    let tenant = options
        .tenant
        .or_else(|| env::var("QTCLOUD_TENANT").ok())
        .unwrap_or_default()
        .trim()
        .to_string();
    let workspace = options
        .workspace
        .or_else(|| env::var("QTCLOUD_WORKSPACE").ok())
        .map(|value| value.trim().to_string())
        .filter(|value| !value.is_empty());
    let project = if workspace.is_some() {
        None
    } else {
        options
            .project
            .or_else(|| env::var("QTCLOUD_PROJECT").ok())
            .map(|value| value.trim().to_string())
            .filter(|value| !value.is_empty())
    };
    let explicit_conversation = options
        .conversation
        .or_else(|| env::var("QTCLOUD_CONVERSATION_ID").ok())
        .or_else(|| env::var("QTCLOUD_AGENT_ID").ok())
        .map(|value| value.trim().to_string())
        .filter(|value| !value.is_empty());

    let client = Client::new(base.clone(), token, tenant.clone());
    if options.reset {
        clear_cached(&tenant);
    }
    let cached = if explicit_conversation.is_none() && !options.new_conversation && !options.reset {
        load_cached(&tenant, &base)
    } else {
        None
    };
    let auto_recreate = explicit_conversation.is_none();
    let (conversation_id, created) = if let Some(id) = explicit_conversation {
        (id, false)
    } else if let Some(id) = cached {
        (id, false)
    } else {
        let id = create_conversation(&client).map_err(HttpFailure::into_cmd)?;
        save_cached(&tenant, &base, &id);
        (id, true)
    };
    if created {
        eprintln!("对话: {conversation_id}");
    } else {
        eprintln!("使用对话: {conversation_id}");
    }

    let mut session = Session {
        client: &client,
        conversation_id,
        tenant: &tenant,
        base: &base,
        workspace: workspace.as_deref(),
        project: project.as_deref(),
        raw: options.raw,
        apply: options.apply,
        auto_recreate,
    };

    let message = options.message.join(" ").trim().to_string();
    if !message.is_empty() {
        return session.chat_round(&message);
    }

    eprintln!("输入消息开始对话，输入 /exit 退出。");
    loop {
        print!("> ");
        let _ = std::io::stdout().flush();
        let mut line = String::new();
        let read = std::io::stdin().read_line(&mut line).unwrap_or(0);
        if read == 0 {
            break;
        }
        let text = line.trim();
        if text.is_empty() {
            continue;
        }
        if text == "/exit" || text == "exit" {
            break;
        }
        if let Err(e) = session.chat_round(text) {
            eprintln!("错误: {}", e.message);
        }
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn read_auth_token_from_credentials() {
        let dir = std::env::temp_dir().join(format!("qtcloud-cli-test-{}", std::process::id()));
        assert!(fs::create_dir_all(&dir).is_ok());
        let path = dir.join("credentials.json");
        assert!(fs::write(
            &path,
            r#"{"https://api.quanttide.com/qtcloud-auth":{"token":"qtpat_demo","name":"test"}}"#
        )
        .is_ok());
        assert_eq!(
            read_auth_token(&path, "https://api.quanttide.com/qtcloud-auth").as_deref(),
            Some("qtpat_demo")
        );
        assert_eq!(read_auth_token(&path, "https://auth.example.com"), None);
        let _ = fs::remove_dir_all(&dir);
    }

    #[test]
    fn read_auth_token_missing_file() {
        assert_eq!(
            read_auth_token(
                Path::new("/nonexistent/credentials.json"),
                "https://api.quanttide.com/qtcloud-auth"
            ),
            None
        );
    }
}
