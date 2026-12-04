<script setup lang="ts">
import { ref } from "vue";
import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { api } from "../../../shared/api/client";
import type { Listing } from "../../../shared/api/models";
import { price, date, media } from "../../../shared/lib/format";
import CategoryArt from "../../../shared/ui/CategoryArt.vue";
const props = defineProps<{ item: Listing }>();
const qc = useQueryClient();
const error = ref("");
const favorite = useMutation({
  mutationFn: () => api.favorite(props.item.id, !props.item.favorite),
  onSuccess: () =>
    qc.invalidateQueries({
      predicate: (q) =>
        ["listings", "favorites", "recommendations", "listing"].includes(
          String(q.queryKey[0]),
        ),
    }),
  onError: (e: Error) => (error.value = e.message),
});
</script>
<template>
  <article class="listing-card">
    <div class="card-cover" :class="'art-' + (item.category_id % 6)">
      <RouterLink :to="`/listings/${item.id}`" :aria-label="item.title"
        ><img
          v-if="item.photos?.length"
          :src="media(item.photos[0])"
          :alt="item.title"
          loading="lazy" /><CategoryArt
          v-else
          :index="item.category_id - 1" /></RouterLink
      ><span v-if="item.price_mode === 'free'" class="cover-badge"
        >Для портфолио</span
      ><button
        class="favorite-button"
        :class="{ selected: item.favorite }"
        :aria-label="item.favorite ? 'Убрать из избранного' : 'В избранное'"
        :aria-pressed="item.favorite"
        :disabled="favorite.isPending.value"
        @click="favorite.mutate()"
      >
        <Icon name="heart" :size="20" />
      </button>
    </div>
    <RouterLink :to="`/listings/${item.id}`" class="card-title">{{
      item.title
    }}</RouterLink
    ><strong class="card-price">{{ price(item) }}</strong
    ><span v-if="item.kind === 'request'" class="request-badge"
      >Ищу помощь</span
    >
    <p class="card-meta">{{ item.author_name }}</p>
    <p class="card-meta location">
      <Icon name="pin" :size="12" />{{ item.campus || "ДГТУ" }}
    </p>
    <p class="card-date">{{ date(item.created_at) }}</p>
    <p v-if="error" class="inline-error" role="alert">{{ error }}</p>
  </article>
</template>
