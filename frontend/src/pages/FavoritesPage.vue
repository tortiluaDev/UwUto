<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { api } from "../shared/api/client";
import ListingCard from "../entities/listing/ui/ListingCard.vue";
const query = useQuery({ queryKey: ["favorites"], queryFn: api.favorites });
</script>
<template>
  <section class="page">
    <h1>Избранное</h1>
    <p class="muted">Сохрани то, что может пригодиться.</p>
    <AsyncState
      :loading="query.isPending.value"
      :error="query.error.value"
      :empty="!query.data.value?.length"
      message="Здесь будут понравившиеся услуги"
      action="Нажми на сердечко в объявлении."
      @retry="query.refetch()"
    />
    <div class="listing-grid">
      <ListingCard
        v-for="item in query.data.value"
        :key="item.id"
        :item="item"
      />
    </div>
  </section>
</template>
