import type { Listing } from "../api/models";
export const price = (item: Pick<Listing, "price_mode" | "price_minor">) =>
  item.price_mode === "free"
    ? "Бесплатно"
    : item.price_mode === "negotiable"
      ? "Договорная"
      : `${new Intl.NumberFormat("ru-RU").format(item.price_minor / 100)} ₽`;
export const date = (value: string) =>
  value
    ? new Intl.DateTimeFormat("ru-RU", {
        day: "numeric",
        month: "short",
      }).format(new Date(value))
    : "";
export const media = (value: string) =>
  !value
    ? ""
    : value.startsWith("/api/")
      ? value
      : `/api/media/${value.split("/").map(encodeURIComponent).join("/")}`;
