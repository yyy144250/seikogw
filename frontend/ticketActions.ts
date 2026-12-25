type Extension = {
  id: string;
  name: string;
  state: string;
  grants: string[] | null;
  contributes: { actions: { id: string; title: string }[] | null };
};

export function ticketActions(list: Extension[] | null) {
  return (list ?? []).flatMap((x) =>
    x.state === "active" && x.grants?.includes("request:read-selected")
      ? (x.contributes.actions ?? []).map((action) => ({
          owner: x.id,
          id: action.id,
          label: action.title + " · " + x.name,
        }))
      : [],
  );
}

// Re-check the exact displayed content and current grant before writing.
// A closed preview or a changed registry invalidates an in-flight copy.
export async function copyTicket(
  displayed: string,
  refresh: () => Promise<string>,
  alive: () => boolean,
  write: (text: string) => Promise<void>,
) {
  if (!displayed || !alive() || (await refresh()) !== displayed || !alive())
    return false;
  await write(displayed);
  return true;
}
