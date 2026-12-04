<script setup lang="ts">
import { computed, onMounted, onScopeDispose, ref } from "vue";
import { useMe, useMeta } from "../shared/api/queries";
import { useRoute } from "vue-router";
import { provideChatRealtime } from "../features/chat/model/realtime";
const me = useMe();
const meta = useMeta();
const route = useRoute();
const activeChatId = computed(() =>
  route.path.startsWith("/chats/") ? Number(route.params.id) || 0 : 0,
);
provideChatRealtime(me.data, activeChatId);
const ready = computed(() => !me.isPending.value);
const allowed = computed(
  () =>
    route.path === "/auth" ||
    route.path === "/profile" ||
    (me.data.value && !me.data.value.verification_required) ||
    me.data.value?.verified ||
    me.data.value?.role === "admin",
);
const viewportHeight = ref(window.visualViewport?.height || window.innerHeight);
function resizeViewport() {
  viewportHeight.value = window.visualViewport?.height || window.innerHeight;
}
onMounted(() =>
  window.visualViewport?.addEventListener("resize", resizeViewport),
);
onScopeDispose(() =>
  window.visualViewport?.removeEventListener("resize", resizeViewport),
);
const verificationRequired = computed(
  () => meta.data.value?.verification_required ?? true,
);
const nav = [
  { to: "/", icon: "search", label: "Лента" },
  { to: "/favorites", icon: "heart", label: "Избранное" },
  { to: "/listings/new", icon: "plus", label: "Создать" },
  { to: "/chats", icon: "chat", label: "Чаты" },
  { to: "/profile", icon: "user", label: "Профиль" },
];
</script>
<template>
  <div
    class="mobile-app"
    :class="{ 'chat-open': !!activeChatId && allowed }"
    :style="{ '--chat-viewport-height': `${viewportHeight}px` }"
  >
    <a class="skip-link" href="#content">К содержимому</a>
    <header class="top-header">
      <RouterLink to="/" class="brand" aria-label="UwUto — на главную"
        ><span>U</span><span>w</span><span>U</span><span>t</span><span>o</span
        ><i></i></RouterLink
      ><span class="university"
        ><Icon name="pin" :size="14" /> ДГТУ, Ростов-на-Дону</span
      >
    </header>
    <main id="content">
      <div v-if="!ready" class="state">Загружаем…</div>
      <RouterView v-else-if="allowed" />
      <section v-else class="welcome">
        <div class="welcome-art"><Icon name="shield" :size="60" /></div>
        <h1>Свои помогут</h1>
        <p>
          Обменивайся навыками, находи помощь и знакомься со студентами ДГТУ.
        </p>
        <template v-if="!me.data.value"
          ><RouterLink class="button" to="/auth"
            >Войти или зарегистрироваться</RouterLink
          >
          <p class="muted small">
            {{
              verificationRequired
                ? "Объявления и чаты доступны проверенным студентам."
                : "Зарегистрируйся и начни общаться сразу."
            }}
          </p></template
        ><template v-else
          ><h2>Остался один шаг</h2>
          <p>
            Подтверди, что учишься в ДГТУ. Администратор проверит студенческий
            при личной встрече.
          </p>
          <RouterLink class="button" to="/profile"
            >Перейти к проверке</RouterLink
          ></template
        >
        <div class="welcome-points">
          <p>
            <Icon name="check" />
            {{
              verificationRequired
                ? "Только проверенные студенты"
                : "Знакомства и помощь в ДГТУ"
            }}
          </p>
          <p><Icon name="check" /> Бесплатно или за твою цену</p>
          <p><Icon name="check" /> Встречайтесь прямо в вузе</p>
        </div>
      </section>
    </main>
    <footer class="bottom-nav" aria-label="Основная навигация">
      <RouterLink
        v-for="item in nav"
        :key="item.to"
        :to="item.to"
        :class="{ create: item.icon === 'plus' }"
        ><span class="nav-icon"><Icon :name="item.icon" :size="22" /></span
        ><span>{{ item.label }}</span></RouterLink
      >
    </footer>
  </div>
</template>
