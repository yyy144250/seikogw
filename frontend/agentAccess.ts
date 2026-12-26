export type Access = {
  Enabled: boolean;
  Amounts: boolean;
  Codex: string;
  Claude: string;
};

export function configText(view: Access, client: "Codex" | "Claude Code") {
  return client === "Codex" ? view.Codex : view.Claude;
}
