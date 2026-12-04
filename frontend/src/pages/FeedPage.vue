<script setup lang="ts">
import { computed, ref } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { api, type ListingQuery } from "../shared/api/client";
import { useMeta } from "../shared/api/queries";
import ListingCard from "../entities/listing/ui/ListingCard.vue";
import CategoryArt from "../shared/ui/CategoryArt.vue";
const meta = useMeta();
const text = ref("");
const filters = ref(false);
const mode = ref("all");
const query = ref<ListingQuery>({ sort: "newest", page: 1, page_size: 20 });
const feed = useQuery({
  queryKey: computed(() => ["listings", query.value]),
  queryFn: () => api.listings(query.value),
  enabled: computed(() => mode.value === "all"),
});
const rec = useQuery({
  queryKey: ["recommendations"],
  queryFn: api.recommendations,
  enabled: computed(() => mode.value === "recommended"),
});
const items = computed(() =>
  mode.value === "all" ? feed.data.value?.items : rec.data.value,
);
const active = computed(() => (mode.value === "all" ? feed : rec));
function search() {
  query.value = { ...query.value, q: text.value.trim(), page: 1 };
}
function category(id?: number) {
  query.value = { ...query.value, category_id: id, page: 1 };
  mode.value = "all";
}
</script>
<template>
  <section class="feed">
    <form class="search-bar" @submit.prevent="search">
      <Icon name="search" /><input
        v-model="text"
        aria-label="Поиск услуг"
        placeholder="Найти помощь среди своих"
      /><button type="submit" aria-label="Найти"><Icon name="search" /></button>
    </form>
    <div class="campus-banner">
      <div>
        <strong>Умеешь? Помоги.</strong>
        <p>Нужна помощь? Здесь свои.</p>
        <span
          ><Icon name="shield" :size="14" />
          {{
            meta.data.value?.verification_required
              ? "Проверенные студенты ДГТУ"
              : "Помощь и знакомства в ДГТУ"
          }}</span
        >
      </div>
      <div class="banner-art"><span>✦</span><span>☺</span><span>✦</span></div>
    </div>
    <div class="category-scroll">
      <button
        class="category-item"
        :class="{ active: !query.category_id }"
        @click="category()"
      >
        <span class="category-circle all-categories"
          ><Icon name="menu" :size="25" /></span
        ><span>Все услуги</span></button
      ><button
        v-for="(c, i) in meta.data.value?.categories"
        :key="c.id"
        class="category-item"
        :class="{ active: query.category_id === c.id }"
        @click="category(c.id)"
      >
        <span class="category-circle" :class="'art-' + (i % 6)"
          ><CategoryArt :index="i" /></span
        ><span>{{ c.name }}</span>
      </button>
    </div>
    <div class="feed-tools">
      <div class="segmented">
        <button :class="{ active: mode === 'all' }" @click="mode = 'all'">
          Все</button
        ><button
          :class="{ active: mode === 'recommended' }"
          @click="mode = 'recommended'"
        >
          Для тебя <span>✦</span>
        </button>
      </div>
      <button
        class="filter-button"
        :aria-expanded="filters"
        @click="filters = !filters"
      >
        <Icon name="filter" /> Фильтры
      </button>
    </div>
    <form v-if="filters" class="filter-panel" @submit.prevent="filters = false">
      <label
        >Тип объявления<select v-model="query.kind">
          <option :value="undefined">Любой</option>
          <option value="offer">Предлагаю услугу</option>
          <option value="request">Ищу помощь</option>
        </select></label
      ><label
        >Цена<select v-model="query.price_mode">
          <option :value="undefined">Любая</option>
          <option value="free">Бесплатно</option>
          <option value="fixed">Фиксированная</option>
          <option value="negotiable">Договорная</option>
        </select></label
      ><label
        >Факультет<select v-model="query.faculty_id">
          <option :value="undefined">Все факультеты</option>
          <option
            v-for="f in meta.data.value?.faculties"
            :key="f.id"
            :value="f.id"
          >
            {{ f.name }}
          </option>
        </select></label
      ><label
        >Корпус<input
          v-model="query.campus"
          placeholder="Например, Главный корпус" /></label
      ><button
        class="button"
        @click="
          mode = 'all';
          query.page = 1;
        "
      >
        Показать</button
      ><button
        type="button"
        class="text-button"
        @click="
          query = { sort: 'newest', page: 1, page_size: 20 };
          text = '';
          mode = 'all';
        "
      >
        Сбросить фильтры
      </button>
    </form>
    <div class="section-title">
      <h1>{{ mode === "all" ? "Услуги рядом" : "Подобрали для тебя" }}</h1>
      <select
        v-if="mode === 'all'"
        v-model="query.sort"
        aria-label="Сортировка"
      >
        <option value="newest">Сначала новые</option>
        <option value="price_asc">Дешевле</option>
        <option value="price_desc">Дороже</option>
      </select>
    </div>
    <p v-if="mode === 'recommended'" class="muted small">
      По интересам, факультету, корпусу и свежести.
      <RouterLink to="/profile">Настроить интересы</RouterLink>
    </p>
    <AsyncState
      :loading="active.isPending.value"
      :error="active.error.value"
      :empty="!items?.length"
      message="Пока нет подходящих объявлений"
      action="Попробуй другую категорию или убери фильтры."
      @retry="active.refetch()"
    />
    <div v-if="items?.length" class="listing-grid">
      <ListingCard v-for="item in items" :key="item.id" :item="item" />
    </div>
    <div
      v-if="mode === 'all' && (feed.data.value?.total || 0) > 20"
      class="pagination"
    >
      <button
        :disabled="query.page === 1"
        @click="query.page = (query.page || 1) - 1"
      >
        Назад</button
      ><span
        >{{ query.page }} /
        {{ Math.ceil((feed.data.value?.total || 0) / 20) }}</span
      ><button
        :disabled="(query.page || 1) * 20 >= (feed.data.value?.total || 0)"
        @click="query.page = (query.page || 1) + 1"
      >
        Дальше
      </button>
    </div>
  </section>
</template>
