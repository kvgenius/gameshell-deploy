import type { TargetStatus } from "./api";
import { refreshAllStatuses, refreshDeployConf, refreshStatus } from "./appPanel";
import { state, notify } from "./state";
import { el, iconButton, section } from "./ui";

const targetNames: Record<string, string> = {
  digitalocean: "Digital Ocean",
  holocron: "Home server",
};

const stateLabels: Record<string, string> = {
  up: "Up",
  partial: "Partial",
  down: "Down",
  unknown: "Unknown",
};

// Where the selected game is deployed, asked live on every deployment target
// rather than only the one deploy.conf names, so a copy left running somewhere
// else shows up. The refresh button re-asks right away (the app otherwise
// re-checks when its window gets focus and every few minutes).
export function createTargetsPanel(): { el: HTMLElement; render: () => void } {
  const card = section("Where it's deployed", "Checked live on every deployment target.", "targets-panel");
  const list = el("div", "target-list");
  const refreshButton = iconButton("refresh", "Check again");
  card.actions.append(refreshButton);
  card.body.append(list);

  let busy = false;
  refreshButton.onclick = async () => {
    const game = state.appName;
    busy = true;
    render();
    try {
      await refreshStatus();
      await refreshDeployConf(game);
      await refreshAllStatuses();
    } catch {
      // The next automatic check tries again.
    } finally {
      busy = false;
      notify();
    }
  };

  function row(t: TargetStatus, recorded: boolean): HTMLElement {
    const r = el("div", "target-row");
    const dot = el("span", `dot ${t.state === "up" ? "ok" : t.state === "partial" || t.state === "unknown" ? "fail" : ""}`);
    const name = el("span", "target-name", targetNames[t.target] ?? t.target);
    const tag = el("span", `tag ${t.state === "up" ? "tag-ok" : t.state === "partial" ? "tag-fail" : ""}`, stateLabels[t.state] ?? t.state);
    const detail = el("span", "target-detail", t.error ? `${t.detail} ${t.error}` : t.detail);
    r.append(dot, name, tag);
    if (recorded) {
      const mark = el("span", "tag tag-accent", "this app manages it here");
      mark.title = "Redeploy, Teardown and Funnel act on this target.";
      r.append(mark);
    }
    r.append(detail);
    return r;
  }

  function render() {
    const status = state.status;
    const targets = status?.targets ?? [];
    const show = Boolean(state.appName) && !state.loadingGame && state.deployConfFound && targets.length > 0;
    card.el.style.display = show ? "" : "none";
    refreshButton.disabled = busy;
    refreshButton.classList.toggle("spinning", busy);
    if (!show || !status) return;
    const recordedTarget = status.holocron ? "holocron" : "digitalocean";
    list.replaceChildren(...targets.map((t) => row(t, t.target === recordedTarget)));
  }

  render();
  return { el: card.el, render };
}
