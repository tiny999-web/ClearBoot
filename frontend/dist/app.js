const state = {
  items: [],
  filter: "all",
  query: "",
  includeTasks: true,
  busy: false,
};

const elements = {
  items: document.getElementById("items"),
  empty: document.getElementById("empty"),
  status: document.getElementById("status"),
  refresh: document.getElementById("refresh"),
  search: document.getElementById("search"),
  includeTasks: document.getElementById("includeTasks"),
  total: document.getElementById("total"),
  enabled: document.getElementById("enabled"),
  disabled: document.getElementById("disabled"),
  admin: document.getElementById("admin"),
  countText: document.getElementById("countText"),
  toast: document.getElementById("toast"),
};

let toastTimer = 0;

function toast(message, isError = false) {
  clearTimeout(toastTimer);
  elements.toast.textContent = message;
  elements.toast.classList.toggle("error", isError);
  elements.toast.classList.add("show");
  toastTimer = setTimeout(() => elements.toast.classList.remove("show"), 3600);
}

function setStatus(message, mode = "") {
  elements.status.className = `status ${mode}`.trim();
  elements.status.textContent = message;
}

function sourceLabel(source) {
  const labels = {
    HKCU: "注册表",
    HKLM: "系统",
    StartupFolder: "文件夹",
    TaskScheduler: "任务",
  };
  return labels[source] || "未知";
}

function sourceTip(item) {
  if (item.source === "TaskScheduler" && item.trigger) {
    const trigger = item.trigger === "Boot" ? "开机启动" : "登录启动";
    return item.lastRun && item.lastRun !== "Never" ? `${trigger} · 上次 ${item.lastRun}` : trigger;
  }
  if (item.source === "HKLM") return "影响所有用户";
  if (item.source === "HKCU") return "仅当前用户";
  return "启动文件夹";
}

function visibleItems() {
  const query = state.query.trim().toLowerCase();
  return state.items.filter((item) => {
    if (state.filter === "disabled" && item.state !== "Disabled") return false;
    if (state.filter !== "all" && state.filter !== "disabled" && item.source !== state.filter) return false;
    if (!query) return true;
    return [item.name, item.path, item.source, item.location].join(" ").toLowerCase().includes(query);
  });
}

function toggleButton(item) {
  const enabled = item.state === "Enabled";
  return `<button class="toggle ${enabled ? "disable" : "enable"}" data-id="${encodeURIComponent(item.id)}" data-enabled="${enabled}">${enabled ? "禁用" : "启用"}</button>`;
}

function render() {
  const visible = visibleItems();
  elements.items.innerHTML = visible.map((item) => {
    const enabled = item.state === "Enabled";
    return `
      <article class="item">
        <div class="source-icon ${item.source}">${sourceLabel(item.source)}</div>
        <div>
          <div class="item-title">
            <strong title="${escapeHtml(item.name)}">${escapeHtml(item.name)}</strong>
            <span class="tag">${sourceTip(item)}</span>
          </div>
          <div class="path" title="${escapeHtml(item.path)}">${escapeHtml(item.path || "未提供执行路径")}</div>
        </div>
        <div class="location" title="${escapeHtml(item.location)}">${escapeHtml(item.location)}</div>
        <div><span class="state ${enabled ? "" : "off"}">${enabled ? "已启用" : "已禁用"}</span></div>
        ${toggleButton(item)}
      </article>
    `;
  }).join("");

  elements.empty.classList.toggle("hidden", visible.length !== 0);
  elements.countText.textContent = `${visible.length} 个项目`;
}

function escapeHtml(value) {
  return String(value ?? "").replace(/[&<>"']/g, (ch) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
  }[ch]));
}

function updateMetrics() {
  const enabled = state.items.filter((item) => item.state === "Enabled").length;
  elements.total.textContent = state.items.length;
  elements.enabled.textContent = enabled;
  elements.disabled.textContent = state.items.length - enabled;
}

async function load({ preserveStatus = false } = {}) {
  if (state.busy) return;
  state.busy = true;
  elements.refresh.disabled = true;
  if (!preserveStatus) setStatus("正在扫描启动入口…", "busy");

  try {
    state.items = await window.go.main.App.Scan(state.includeTasks) || [];
    const isAdmin = await window.go.main.App.IsAdmin();
    elements.admin.textContent = isAdmin ? "管理员" : "受限";
    updateMetrics();
    render();
    setStatus(state.includeTasks ? "扫描完成：注册表、文件夹和计划任务" : "扫描完成：注册表和启动文件夹");
  } catch (error) {
    setStatus(`扫描失败：${error.message || error}`, "error");
    toast(`扫描失败：${error.message || error}`, true);
  } finally {
    state.busy = false;
    elements.refresh.disabled = false;
  }
}

async function toggleItem(button) {
  const id = decodeURIComponent(button.dataset.id);
  const enabled = button.dataset.enabled === "true";
  button.disabled = true;
  button.textContent = "处理中";
  try {
    await window.go.main.App.Toggle(id, !enabled);
    await load({ preserveStatus: true });
    toast(!enabled ? "已启用，下次开机生效" : "已禁用，入口已安全移出");
  } catch (error) {
    await load({ preserveStatus: true });
    toast(error.message || String(error), true);
  }
}

elements.refresh.addEventListener("click", () => load());
elements.includeTasks.addEventListener("change", () => {
  state.includeTasks = elements.includeTasks.checked;
  load();
});
elements.search.addEventListener("input", () => {
  state.query = elements.search.value;
  render();
});
document.querySelectorAll(".filter").forEach((button) => {
  button.addEventListener("click", () => {
    document.querySelectorAll(".filter").forEach((item) => item.classList.remove("active"));
    button.classList.add("active");
    state.filter = button.dataset.filter;
    render();
  });
});
elements.items.addEventListener("click", (event) => {
  const button = event.target.closest(".toggle");
  if (button) toggleItem(button);
});

window.go.main.App.IsAdmin().then((isAdmin) => {
  elements.admin.textContent = isAdmin ? "管理员" : "受限";
}).catch(() => {
  elements.admin.textContent = "未知";
});
load();
