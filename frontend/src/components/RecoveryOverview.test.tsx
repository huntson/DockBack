import {it, expect, vi} from "vitest";
import {act} from "react";
import {createRoot} from "react-dom/client";
import {MemoryRouter} from "react-router-dom";
import {api} from "../api";
import RecoveryOverview from "./RecoveryOverview";

it("shows archive totals and takes the operator to the affected node", async () => {
  const request = vi.spyOn(api,"recoveryOverview").mockResolvedValue({
    selected: 100, local: 20, external: 40, targets: 2, unknown: 1, excluded: 3,
    drilled: 1, drill_days: 7, issues: [
      {id:"a", target:"one", node:"host&2", action:"Review missing paths", route:"mounts"},
      {id:"b", target:"two", node:"host&2", action:"Review copy", route:"backup"},
    ]
  });
  const div = document.createElement("div");
  const root = createRoot(div);
  try {
    await act(async () => { root.render(<MemoryRouter><RecoveryOverview nodes={[]} /></MemoryRouter>); });
    expect(div.textContent).toContain("3 explicit mount exclusions");
    expect(div.textContent).toContain("2 items to review");
    expect(div.textContent).toContain("1 / 2");
    const links = Array.from(div.querySelectorAll("a"), a => a.getAttribute("href"));
    expect(links).toContain("/backups/mounts?node=host%262");
    expect(links).toContain("/backups?node=host%262&open=b");
  } finally { act(() => root.unmount()); request.mockRestore(); }
});
