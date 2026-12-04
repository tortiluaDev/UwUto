<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useQuery, useMutation, useQueryClient } from "@tanstack/vue-query";
import { api } from "../shared/api/client";
import { useMe, useMeta } from "../shared/api/queries";
import { price, date, media } from "../shared/lib/format";
import CategoryArt from "../shared/ui/CategoryArt.vue";
const route = useRoute(),
  router = useRouter(),
  qc = useQueryClient(),
  me = useMe(),
  meta = useMeta();
const id = computed(() => Number(route.params.id));
const photo = ref(0);
const query = useQuery({
  queryKey: computed(() => ["listing", id.value]),
  queryFn: () => api.listing(id.value),
});
const author = useQuery({
  queryKey: computed(() => ["user", query.data.value?.author_id]),
  queryFn: () => api.user(query.data.value!.author_id),
  enabled: computed(() => !!query.data.value),
});
const chat = useMutation({
  mutationFn: () => api.conversation(id.value),
  onSuccess: async (c) => {
    await qc.invalidateQueries({ queryKey: ["conversations"] });
    router.push(`/chats/${c.id}`);
  },
});
const favorite = useMutation({
  mutationFn: () => api.favorite(id.value, !query.data.value?.favorite),
  onSuccess: () => qc.invalidateQueries(),
});
const close = useMutation({
  mutationFn: () =>
    api.saveListing(
      {
        kind: query.data.value!.kind,
        title: query.data.value!.title,
        description: query.data.value!.description,
        category_id: query.data.value!.category_id,
        price_mode: query.data.value!.price_mode,
        price_minor: query.data.value!.price_minor,
        campus: query.data.value!.campus,
        photos: query.data.value!.photos,
        status: query.data.value?.status === "closed" ? "active" : "closed",
      },
      id.value,
    ),
  onSuccess: () => qc.invalidateQueries(),
});
</script>
<template>
  <section class="page detail">
    <RouterLink to="/" class="back-link"
      ><Icon name="back" /> Все объявления</RouterLink
    ><AsyncState
      :loading="query.isPending.value"
      :error="query.error.value"
      @retry="query.refetch()"
    /><template v-if="query.data.value"
      ><div
        class="detail-cover"
        :class="'art-' + (query.data.value.category_id % 6)"
      >
        <img
          v-if="query.data.value.photos.length"
          :src="media(query.data.value.photos[photo])"
          :alt="query.data.value.title"
        /><CategoryArt v-else :index="query.data.value.category_id - 1" large />
      </div>
      <div v-if="query.data.value.photos.length > 1" class="photo-dots">
        <button
          v-for="(_, i) in query.data.value.photos"
          :key="i"
          :class="{ active: photo === i }"
          :aria-label="`Фото ${i + 1}`"
          @click="photo = i"
        ></button>
      </div>
      <div class="detail-meta">
        <span>{{
          meta.data.value?.categories.find(
            (c) => c.id === query.data.value?.category_id,
          )?.name
        }}</span
        ><span>{{ date(query.data.value.created_at) }}</span>
      </div>
      <h1>{{ query.data.value.title }}</h1>
      <div class="detail-price">
        <strong>{{ price(query.data.value) }}</strong
        ><button
          class="icon-button"
          :class="{ selected: query.data.value.favorite }"
          :aria-label="
            query.data.value.favorite ? 'Убрать из избранного' : 'В избранное'
          "
          :disabled="favorite.isPending.value"
          @click="favorite.mutate()"
        >
          <Icon name="heart" :size="25" />
        </button>
      </div>
      <span class="tag">{{
        query.data.value.kind === "offer" ? "Предлагаю услугу" : "Ищу помощь"
      }}</span
      ><span v-if="query.data.value.status === 'closed'" class="tag"
        >Объявление закрыто</span
      >
      <p class="description">{{ query.data.value.description }}</p>
      <p class="location">
        <Icon name="pin" />
        {{ query.data.value.campus || "Место встречи обсудим в чате" }}
      </p>
      <RouterLink
        :to="`/users/${query.data.value.author_id}`"
        class="author-panel"
        ><span class="avatar small-avatar">
          <img
            v-if="author.data.value?.avatar_key"
            :src="media(author.data.value.avatar_key)"
            :alt="query.data.value.author_name"
          />
          <span v-else>{{ query.data.value.author_name[0] }}</span>
        </span>
        <div>
          <strong>{{ query.data.value.author_name }}</strong>
          <p class="rating">
            <Icon name="star" :size="14" />
            {{
              author.data.value?.review_count
                ? author.data.value.rating.toFixed(1)
                : "Пока без оценок"
            }}
            <span v-if="author.data.value?.review_count"
              >({{ author.data.value.review_count }})</span
            >
          </p>
          <span v-if="author.data.value?.verified" class="verified"
            ><Icon name="shield" :size="13" /> Студент проверен</span
          >
        </div>
        <Icon name="arrow" /></RouterLink
      ><template v-if="me.data.value?.id === query.data.value.author_id"
        ><RouterLink class="button" :to="`/listings/${id}/edit`"
          >Редактировать</RouterLink
        ><button
          class="button secondary"
          :disabled="close.isPending.value"
          @click="close.mutate()"
        >
          {{
            query.data.value.status === "closed"
              ? "Открыть объявление"
              : "Закрыть объявление"
          }}
        </button></template
      ><template v-else
        ><button
          v-if="query.data.value.status === 'active'"
          class="button"
          :disabled="chat.isPending.value"
          @click="chat.mutate()"
        >
          <Icon name="chat" /> Написать студенту
        </button>
        <p class="small muted">
          Познакомьтесь в чате и договоритесь о встрече в вузе.
        </p></template
      >
      <p
        v-if="chat.error.value || favorite.error.value || close.error.value"
        class="inline-error"
        role="alert"
      >
        {{
          chat.error.value?.message ||
          favorite.error.value?.message ||
          close.error.value?.message
        }}
      </p></template
    >
  </section>
</template>
