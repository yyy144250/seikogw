import type { api } from "./desktop";
import type { BriefSource } from "./Brief";

type Reader = Pick<
  ReturnType<typeof api>,
  "Activity" | "Sessions" | "ProviderHealth"
>;

// Read only the selected local index. Keep the snapshot with each choice so
// the preview cannot silently pick up later requests, even after a refresh.
export async function analysisSources(
  reader: Reader,
  kind: Exclude<BriefSource["Kind"], "daily">,
) {
  if (kind === "request") {
    const { Rows, Snapshot } = await reader.Activity({
      Outlet: true,
      Limit: 12,
      From: Date.now() - 86400000,
    });
    return (Rows ?? [])
      .filter((r) => r.ID && !r.RelayOnly && r.Path !== "local")
      .map((request) => ({
        request,
        source: { Kind: kind, ID: request.ID, Snapshot } satisfies BriefSource,
      }));
  }
  if (kind === "session") {
    const { Rows, Snapshot } = await reader.Sessions({});
    return (Rows ?? [])
      .filter((r) => r.Key)
      .slice(0, 12)
      .map((session) => ({
        session,
        source: { Kind: kind, ID: session.Key, Snapshot } satisfies BriefSource,
      }));
  }
  const { Lines, Snapshot, From, Until } = await reader.ProviderHealth(7);
  return (Lines ?? [])
    .filter((line) => line.Current.Requests + line.Previous.Requests > 0)
    .map((line) => ({
      line,
      source: {
        Kind: kind,
        Snapshot,
        From,
        Until,
        Provider: line.Provider,
        Model: line.Model,
      } satisfies BriefSource,
    }));
}
