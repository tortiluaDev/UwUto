<script setup lang="ts">
import { computed } from "vue";
import { useMe, useMeta } from "../shared/api/queries";
import { useRoute } from "vue-router";
const me = useMe();
useMeta();
const route = useRoute();
const ready = computed(() => !me.isPending.value);
const allowed = computed(
  () =>
    route.path === "/auth" ||
    route.path === "/profile" ||
    me.data.value?.verified ||
    me.data.value?.role === "admin",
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
  <div class="mobile-app">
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
            Объявления и чаты доступны проверенным студентам.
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
          <p><Icon name="check" /> Только проверенные студенты</p>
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
