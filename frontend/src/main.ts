import { createApp } from "vue";
import { VueQueryPlugin, QueryClient } from "@tanstack/vue-query";
import { router } from "./app/router";
import App from "./app/App.vue";
import Icon from "./shared/ui/Icon.vue";
import AsyncState from "./shared/ui/AsyncState.vue";
import "./app/style.css";
const queryClient = new QueryClient({
  defaultOptions: {
    queries: { retry: 1, staleTime: 15000, refetchOnWindowFocus: false },
  },
});
createApp(App)
  .use(router)
  .use(VueQueryPlugin, { queryClient })
  .component("Icon", Icon)
  .component("AsyncState", AsyncState)
  .mount("#app");
