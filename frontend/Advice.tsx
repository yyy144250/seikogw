import { createContext } from "react";
export const Navigate = createContext<((n: number) => void) | undefined>(
  undefined,
);
