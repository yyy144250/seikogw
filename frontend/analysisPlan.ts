import type { BriefPreview } from "./Brief";
import type { AnalysisTarget, AnalysisPlan } from "./ModelAnalysis";

// Only keep the choice for this application session. An account or host
// change needs an explicit selection even when the model name is unchanged.
export function analysisChoice(target: AnalysisTarget, limit: number) {
  const { Entry, Host, Provider, Account, Model } = target;
  return { Entry, Host, Provider, Account, Model, limit };
}
export type Choice = ReturnType<typeof analysisChoice>;

export function resolveChoice(targets: AnalysisTarget[], choice?: Choice) {
  if (!choice) {
    if (targets.length !== 1) return;
    return { target: targets[0], limit: targets[0].MaxOutput };
  }
  const target = targets.find(
    (t) =>
      t.Entry === choice.Entry &&
      t.Host === choice.Host &&
      t.Provider === choice.Provider &&
      t.Account === choice.Account &&
      t.Model === choice.Model,
  );
  if (!target) return;
  // A catalog update can remove a nonstandard cap (e.g. 1,500). Never
  // silently round a previously confirmed choice up to a higher budget.
  const limit = target.OutputLimits.filter((n) => n <= choice.limit).pop();
  if (limit !== undefined) return { target, limit };
}

export function matchesPlan(
  plan: AnalysisPlan,
  target: AnalysisTarget,
  limit: number,
  preview: BriefPreview,
) {
  return (
    !!plan.ID &&
    plan.Expires > Date.now() &&
    plan.OutputLimit === limit &&
    target.OutputLimits.includes(limit) &&
    JSON.stringify(plan.Preview) === JSON.stringify(preview) &&
    JSON.stringify(plan.Target) === JSON.stringify(target)
  );
}

// The desktop accepts one pending ticket. Serialize automatic local previews
// so an older bridge call cannot replace a newer ticket after a quick change.
let queue = Promise.resolve();
export function enqueuePreview(work: () => Promise<void>) {
  queue = queue.then(work, work);
  return queue;
}
