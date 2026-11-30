"use client";

import { createContext, useContext } from "react";
import type { Me } from "@/lib/api";
import { useApi, useLoad } from "@/lib/useApi";

type AppData = { me: Me | null; meError: boolean; reloadMe: () => void };

const Ctx = createContext<AppData>({ me: null, meError: false, reloadMe: () => {} });

export function AppDataProvider({ children }: { children: React.ReactNode }) {
  const api = useApi();
  const { data, error, reload } = useLoad(() => api.me(), api);
  return <Ctx.Provider value={{ me: data, meError: error, reloadMe: reload }}>{children}</Ctx.Provider>;
}

export function useAppData() {
  return useContext(Ctx);
}
