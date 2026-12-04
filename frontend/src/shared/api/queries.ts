import { useQuery } from "@tanstack/vue-query";
import { api } from "./client";
export const useMe = () =>
  useQuery({
    queryKey: ["me"],
    queryFn: async () => {
      try {
        return await api.me();
      } catch (error) {
        if ((error as Error & { status?: number }).status === 401) return null;
        throw error;
      }
    },
    retry: false,
  });
export const useMeta = () =>
  useQuery({ queryKey: ["meta"], queryFn: api.meta, staleTime: Infinity });
