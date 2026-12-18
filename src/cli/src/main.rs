use clap::{Parser, Subcommand};

mod chat;
mod core;

use core::exit;

#[derive(Parser)]
#[command(name = "qtcloud", about = "量潮云命令行工具", version)]
struct Cli {
    #[command(subcommand)]
    command: Commands,
}

#[derive(Subcommand)]
enum Commands {
    /// 与量潮云对话（调试对话入口）
    Chat {
        /// 要发送的消息；省略时进入交互模式
        message: Vec<String>,
        /// 租户标识；缺省读 QTCLOUD_TENANT
        #[arg(long)]
        tenant: Option<String>,
        /// qtcloud-work 工作区名；指定后把工作区产物同步到 Agent 沙箱并注入资料清单；缺省读 QTCLOUD_WORKSPACE
        #[arg(long)]
        workspace: Option<String>,
        /// 已弃用，v0.2.0 下线：附加项目资料；缺省读 QTCLOUD_PROJECT
        #[arg(long)]
        project: Option<String>,
        /// 复用指定对话；缺省复用本地缓存的对话，过期时自动重建
        #[arg(long, alias = "agent")]
        conversation: Option<String>,
        /// 强制创建新对话
        #[arg(long)]
        new: bool,
        /// API 基址；缺省读 QTCLOUD_API_BASE 或 https://api.quanttide.com/qtcloud
        #[arg(long)]
        api_base: Option<String>,
        /// 访问令牌；缺省读 QTCLOUD_TOKEN 或 QTCLOUD_ADMIN_TOKEN
        #[arg(long)]
        token: Option<String>,
        /// 打印原始 SSE 事件
        #[arg(long)]
        raw: bool,
        /// 回复后把待确认的变更写回工作区产物（项目模式已弃用）
        #[arg(long)]
        apply: bool,
        /// 清除本地缓存的对话后重新开始
        #[arg(long)]
        reset: bool,
    },
    /// 内置 agent skills 管理（已迁出：内嵌的 skill 搬到了 qtcloud-devops 仓）
    Skills {
        #[command(subcommand)]
        action: SkillsAction,
    },
}

#[derive(Subcommand)]
enum SkillsAction {
    /// 列出内置 skills（名称与描述）
    List,
    /// 安装内置 skills 到 .agents/skills
    Install {
        /// 只安装指定名称的 skill（缺省安装全部）
        #[arg(long)]
        skill: Option<String>,
        /// 安装目标目录（缺省为当前目录）
        #[arg(long)]
        dir: Option<std::path::PathBuf>,
    },
}

/// 命令错误：消息 + 退出码（语义单点定义在 core::exit，命令不自带字面量）。
pub(crate) struct CmdError {
    pub(crate) message: String,
    pub(crate) code: i32,
}

impl CmdError {
    pub(crate) fn usage(message: String) -> Self {
        Self {
            message,
            code: exit::USAGE,
        }
    }

    fn not_found(message: String) -> Self {
        Self {
            message,
            code: exit::NOT_FOUND,
        }
    }
}

/// 内置 skill 已迁出本仓：qtcloud 侧不再内嵌任何 skill。
///
/// 2026-12-17 迁移：本仓 `src/cli/skills/qtcloud-devops-release/SKILL.md` 搬到
/// `quanttide/qtcloud-devops` 仓的 `assets/skills/qtcloud-devops-release/`（docs 见其 references/qtcloud.md）。
/// 命令保留不删（命令面冻结、废弃不删），但一律按「目标缺席」退 3 并指路。
const MOVED_TO: &str =
    "quanttide/qtcloud-devops 的 assets/skills/（发布 skill 见 qtcloud-devops-release）";

fn skills_gone() -> Result<(), CmdError> {
    Err(CmdError::not_found(format!(
        "qtcloud 仓不再内嵌 skill：已迁到 {MOVED_TO}"
    )))
}

fn main() {
    let cli = Cli::parse();
    let result = match cli.command {
        Commands::Chat {
            message,
            tenant,
            workspace,
            project,
            conversation,
            new,
            api_base,
            token,
            raw,
            apply,
            reset,
        } => chat::run(chat::ChatOptions {
            message,
            tenant,
            workspace,
            project,
            conversation,
            new_conversation: new,
            api_base,
            token,
            raw,
            apply,
            reset,
        }),
        Commands::Skills { action } => match action {
            SkillsAction::List => skills_gone(),
            SkillsAction::Install { .. } => skills_gone(),
        },
    };
    if let Err(e) = result {
        eprintln!("错误: {}", e.message);
        std::process::exit(e.code);
    }
}
