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
