import { useQuery } from "@tanstack/vue-query";
import { api } from "./client";
export const useMe = () =>
  useQuery({ queryKey: ["me"], queryFn: api.me, retry: false });
export const useMeta = () =>
  useQuery({ queryKey: ["meta"], queryFn: api.meta, staleTime: Infinity });
