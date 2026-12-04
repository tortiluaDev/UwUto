<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { useRoute } from "vue-router";
import { api } from "../shared/api/client";
import { useMeta } from "../shared/api/queries";
import { date, media } from "../shared/lib/format";
import ListingCard from "../entities/listing/ui/ListingCard.vue";
const route = useRoute(),
  meta = useMeta();
const id = computed(() => Number(route.params.id));
const user = useQuery({
  queryKey: computed(() => ["user", id.value]),
  queryFn: () => api.user(id.value),
});
const reviews = useQuery({
  queryKey: computed(() => ["reviews", id.value]),
  queryFn: () => api.reviews(id.value),
});
const listings = useQuery({
  queryKey: computed(() => ["listings", "author", id.value]),
  queryFn: () => api.listings({ author_id: id.value }),
});
</script>
<template>
  <section class="page">
    <RouterLink to="/" class="back-link"
      ><Icon name="back" /> В ленту</RouterLink
    ><AsyncState
      :loading="user.isPending.value"
      :error="user.error.value"
      @retry="user.refetch()"
    /><template v-if="user.data.value"
      ><div class="profile-heading">
        <div class="avatar">
          <img
            v-if="user.data.value.avatar_key"
            :src="media(user.data.value.avatar_key)"
            :alt="user.data.value.name"
          /><span v-else>{{ user.data.value.name[0] }}</span>
        </div>
        <div>
          <h1>{{ user.data.value.name }}</h1>
          <p class="rating">
            <Icon name="star" :size="17" />
            {{
              user.data.value.review_count
                ? user.data.value.rating.toFixed(1)
                : "Нет оценок"
            }}
            <span>{{ user.data.value.review_count }} отзывов</span>
          </p>
          <span v-if="user.data.value.verified" class="verified"
            ><Icon name="shield" :size="14" /> Студент проверен</span
          >
        </div>
      </div>
      <p class="muted">
        {{
          meta.data.value?.faculties.find(
            (f) => f.id === user.data.value?.faculty_id,
          )?.name
        }}<span v-if="user.data.value.student_group"
          >, {{ user.data.value.student_group }}</span
        >
      </p>
      <p v-if="user.data.value.campus" class="muted">
        <Icon name="pin" :size="16" /> {{ user.data.value.campus }}
      </p>
      <div
        v-if="user.data.value.interests.length"
        class="interest-list"
        aria-label="Интересы"
      >
        <span
          v-for="categoryId in user.data.value.interests"
          :key="categoryId"
          class="tag"
        >
          {{
            meta.data.value?.categories.find(
              (category) => category.id === categoryId,
            )?.name
          }}
        </span>
      </div>
      <p v-if="user.data.value.bio" class="description">
        {{ user.data.value.bio }}
      </p>
      <h2 class="section-heading">Отзывы</h2>
      <AsyncState
        :loading="reviews.isPending.value"
        :error="reviews.error.value"
        :empty="!reviews.data.value?.length"
        message="Отзывов пока нет"
        @retry="reviews.refetch()" />
      <article v-for="r in reviews.data.value" :key="r.id" class="review">
        <div>
          <RouterLink :to="`/users/${r.author_id}`"
            ><strong>{{ r.author_name }}</strong></RouterLink
          ><span class="muted small">{{ date(r.created_at) }}</span>
        </div>
        <p class="stars" :aria-label="`${r.rating} из 5`">
          {{ "★".repeat(r.rating) }}<span>{{ "★".repeat(5 - r.rating) }}</span>
        </p>
        <p>{{ r.body }}</p>
      </article>
      <h2 class="section-heading">Объявления</h2>
      <AsyncState
        :loading="listings.isPending.value"
        :error="listings.error.value"
        :empty="!listings.data.value?.items.length"
        message="Активных объявлений пока нет"
        @retry="listings.refetch()" />
      <div class="listing-grid">
        <ListingCard
          v-for="item in listings.data.value?.items"
          :key="item.id"
          :item="item"
        /></div
    ></template>
  </section>
</template>
