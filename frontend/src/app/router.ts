import { createRouter, createWebHistory } from "vue-router";
export const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: () => ({ top: 0 }),
  routes: [
    { path: "/", component: () => import("../pages/FeedPage.vue") },
    { path: "/auth", component: () => import("../pages/AuthPage.vue") },
    { path: "/profile", component: () => import("../pages/ProfilePage.vue") },
    { path: "/users/:id", component: () => import("../pages/UserPage.vue") },
    {
      path: "/favorites",
      component: () => import("../pages/FavoritesPage.vue"),
    },
    {
      path: "/listings/new",
      component: () => import("../pages/EditorPage.vue"),
    },
    {
      path: "/listings/:id/edit",
      component: () => import("../pages/EditorPage.vue"),
    },
    {
      path: "/listings/:id",
      component: () => import("../pages/ListingPage.vue"),
    },
    { path: "/chats/:id?", component: () => import("../pages/ChatsPage.vue") },
    { path: "/admin", component: () => import("../pages/AdminPage.vue") },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
});
