import createClient from "openapi-fetch";
import type { paths } from "./schema";
export const client = createClient<paths>({ credentials: "same-origin" });
async function unwrap<T>(
  result: Promise<{ data?: T; error?: { error: string }; response: Response }>,
): Promise<T> {
  const { data, error, response } = await result;
  if (!response.ok)
    throw Object.assign(
      new Error(error?.error || "Не удалось выполнить запрос"),
      { status: response.status },
    );
  return data as T;
}
type Body<
  P extends keyof paths,
  M extends keyof paths[P],
> = paths[P][M] extends {
  requestBody: { content: { "application/json": infer B } };
}
  ? B
  : never;
export type ProfileInput = Body<"/api/me", "patch">;
export type ListingInput = Body<"/api/listings", "post">;
export type ListingQuery = NonNullable<
  paths["/api/listings"]["get"]["parameters"]["query"]
>;
export const api = {
  meta: () => unwrap(client.GET("/api/meta")),
  me: () => unwrap(client.GET("/api/me")),
  login: (body: Body<"/api/auth/login", "post">) =>
    unwrap(client.POST("/api/auth/login", { body })),
  register: (body: Body<"/api/auth/register", "post">) =>
    unwrap(client.POST("/api/auth/register", { body })),
  logout: () => unwrap(client.POST("/api/auth/logout")),
  saveProfile: (body: ProfileInput) =>
    unwrap(client.PATCH("/api/me", { body })),
  user: (id: number) =>
    unwrap(client.GET("/api/users/{id}", { params: { path: { id } } })),
  reviews: (id: number) =>
    unwrap(client.GET("/api/users/{id}/reviews", { params: { path: { id } } })),
  listings: (query: ListingQuery) =>
    unwrap(client.GET("/api/listings", { params: { query } })),
  listing: (id: number) =>
    unwrap(client.GET("/api/listings/{id}", { params: { path: { id } } })),
  saveListing: (body: ListingInput, id?: number) =>
    id
      ? unwrap(
          client.PATCH("/api/listings/{id}", {
            params: { path: { id } },
            body,
          }),
        )
      : unwrap(client.POST("/api/listings", { body })),
  favorite: (id: number, active: boolean) =>
    active
      ? unwrap(
          client.PUT("/api/listings/{id}/favorite", {
            params: { path: { id } },
          }),
        )
      : unwrap(
          client.DELETE("/api/listings/{id}/favorite", {
            params: { path: { id } },
          }),
        ),
  favorites: () => unwrap(client.GET("/api/favorites")),
  recommendations: () => unwrap(client.GET("/api/recommendations")),
  conversations: () => unwrap(client.GET("/api/conversations")),
  conversation: (listing_id: number) =>
    unwrap(client.POST("/api/conversations", { body: { listing_id } })),
  messages: (id: number) =>
    unwrap(
      client.GET("/api/conversations/{id}/messages", {
        params: { path: { id } },
      }),
    ),
  send: (id: number, body: string) =>
    unwrap(
      client.POST("/api/conversations/{id}/messages", {
        params: { path: { id } },
        body: { body },
      }),
    ),
  review: (id: number, rating: number, body: string) =>
    unwrap(
      client.POST("/api/conversations/{id}/reviews", {
        params: { path: { id } },
        body: { rating, body },
      }),
    ),
  verify: () => unwrap(client.POST("/api/verifications")),
  verifications: () => unwrap(client.GET("/api/admin/verifications")),
  decide: (id: number, approve: boolean, reason: string) =>
    unwrap(
      client.POST("/api/admin/verifications/{id}", {
        params: { path: { id } },
        body: { approve, reason },
      }),
    ),
  upload: (file: File) => {
    const body = new FormData();
    body.set("file", file);
    return unwrap(
      client.POST("/api/uploads", {
        body: { file: "" },
        bodySerializer: () => body,
      }),
    );
  },
};
