// selection.ts：处理目录多选。再次点击一组已全选的模型会取消这一组。
export function batch(ids: string[], group: string[]) {
  const set = new Set(ids);
  if (group.every((id) => set.has(id)))
    return ids.filter((id) => !group.includes(id));
  return [...new Set([...ids, ...group])];
}
export function move(ids: string[], index: number, step: number) {
  const next = [...ids],
    j = index + step;
  if (j >= 0 && j < ids.length && index >= 0 && index < ids.length)
    [next[index], next[j]] = [next[j], next[index]];
  return next;
}

// 同名模型按订阅来源区分。快捷操作只追加本次明确选择的账号。
export function codexAdditions(
  models: {
    ID: string;
    Responses: boolean;
    Hidden: boolean;
    Source: { Plan: string; Label: string };
  }[],
  selected: string[],
) {
  const chosen = new Set(selected);
  const plans = new Map<string, { label: string; ids: string[] }>();
  for (const m of models) {
    if (!m.Source.Plan || m.Hidden || !m.Responses) continue;
    const group = plans.get(m.Source.Plan) ?? {
      label: m.Source.Label,
      ids: [] as string[],
    };
    if (!chosen.has(m.ID)) group.ids.push(m.ID);
    plans.set(m.Source.Plan, group);
  }
  return plans;
}
