// One instance per BriefPanel. The confirmation owns dismissal until it
// settles, including while the separate cancellation request is in flight.
export function createAnalysisGuard() {
  let current:
    | {
        id: string;
        blocked: () => void;
        canceling: boolean;
      }
    | undefined;
  return {
    start(id: string, blocked: () => void) {
      if (!id || current) return false;
      current = { id, blocked, canceling: false };
      return true;
    },
    dismiss(close: () => void) {
      if (current) current.blocked();
      else close();
    },
    finish(id: string) {
      if (current?.id === id) current = undefined;
    },
    async cancel(
      id: string,
      send: (id: string) => Promise<void>,
      failed: () => void,
    ) {
      const run = current;
      if (!run || run.id !== id || run.canceling) return;
      run.canceling = true;
      try {
        await send(id);
      } catch {
        if (current === run) {
          run.canceling = false;
          failed();
        }
      }
    },
  };
}

export type AnalysisGuard = ReturnType<typeof createAnalysisGuard>;
