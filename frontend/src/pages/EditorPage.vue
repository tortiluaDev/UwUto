<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useQuery, useMutation, useQueryClient } from "@tanstack/vue-query";
import { api, type ListingInput } from "../shared/api/client";
import { useMeta } from "../shared/api/queries";
import { media } from "../shared/lib/format";
const route = useRoute(),
  router = useRouter(),
  qc = useQueryClient(),
  meta = useMeta();
const id = computed(() => Number(route.params.id) || undefined);
const amount = ref(0),
  uploading = ref(false),
  uploadError = ref("");
const form = reactive<ListingInput>({
  kind: "offer",
  title: "",
  description: "",
  category_id: 1,
  price_mode: "free",
  price_minor: 0,
  campus: "",
  status: "active",
  photos: [],
});
const existing = useQuery({
  queryKey: computed(() => ["listing", id.value]),
  queryFn: () => api.listing(id.value!),
  enabled: computed(() => !!id.value),
});
watch(
  existing.data,
  (item) => {
    if (item) {
      Object.assign(form, {
        kind: item.kind,
        title: item.title,
        description: item.description,
        category_id: item.category_id,
        price_mode: item.price_mode,
        price_minor: item.price_minor,
        campus: item.campus,
        status: item.status,
        photos: [...item.photos],
      });
      amount.value = item.price_minor / 100;
    }
  },
  { immediate: true },
);
const save = useMutation({
  mutationFn: () =>
    api.saveListing(
      {
        ...form,
        price_minor:
          form.price_mode === "fixed" ? Math.round(amount.value * 100) : 0,
      },
      id.value,
    ),
  onSuccess: async (item) => {
    await qc.invalidateQueries();
    router.push(`/listings/${item.id}`);
  },
});
async function upload(e: Event) {
  const files = Array.from((e.target as HTMLInputElement).files || []);
  uploadError.value = "";
  if ((form.photos?.length || 0) + files.length > 5) {
    uploadError.value = "Можно добавить до 5 фотографий";
    return;
  }
  uploading.value = true;
  try {
    for (const file of files) {
      if (file.size > 5 * 1024 * 1024)
        throw new Error("Каждое фото должно быть меньше 5 МБ");
      const result = await api.upload(file);
      form.photos!.push(result.key);
    }
  } catch (e) {
    uploadError.value = (e as Error).message;
  } finally {
    uploading.value = false;
  }
}
</script>
<template>
  <section class="page">
    <RouterLink to="/" class="back-link"
      ><Icon name="back" /> В ленту</RouterLink
    >
    <h1>{{ id ? "Редактировать" : "Новое объявление" }}</h1>
    <AsyncState
      v-if="id"
      :loading="existing.isPending.value"
      :error="existing.error.value"
      @retry="existing.refetch()"
    />
    <form
      v-if="!id || existing.data.value"
      class="form"
      @submit.prevent="save.mutate()"
    >
      <fieldset>
        <legend>Что хочешь сделать?</legend>
        <div class="radio-row">
          <label
            ><input v-model="form.kind" type="radio" value="offer" />Предложить
            услугу</label
          ><label
            ><input v-model="form.kind" type="radio" value="request" />Найти
            помощь</label
          >
        </div>
      </fieldset>
      <label
        >Название<input
          v-model="form.title"
          required
          minlength="5"
          maxlength="120"
          placeholder="Например, сверстаю сайт для портфолио" /></label
      ><label
        >Категория<select v-model="form.category_id">
          <option
            v-for="c in meta.data.value?.categories"
            :key="c.id"
            :value="c.id"
          >
            {{ c.name }}
          </option>
        </select></label
      ><label
        >Описание<textarea
          v-model="form.description"
          required
          minlength="10"
          maxlength="5000"
          rows="5"
          placeholder="Что предлагаешь, какой результат и сколько времени понадобится?"
        ></textarea></label
      ><label
        >Стоимость<select v-model="form.price_mode">
          <option value="free">Бесплатно — для опыта и портфолио</option>
          <option value="fixed">Фиксированная цена</option>
          <option value="negotiable">Договорная</option>
        </select></label
      ><label v-if="form.price_mode === 'fixed'"
        >Цена, ₽<input
          v-model.number="amount"
          type="number"
          min="0.01"
          max="1000000"
          step="0.01"
          required /></label
      ><label
        >Где удобно встретиться?<input
          v-model="form.campus"
          maxlength="100"
          placeholder="Например, Главный корпус" /></label
      ><label class="upload-box"
        ><Icon name="upload" :size="28" /><strong>{{
          uploading ? "Загружаем…" : "Добавить фотографии"
        }}</strong
        ><span>До 5 фото, JPG, PNG или WebP, до 5 МБ</span
        ><input
          type="file"
          accept="image/jpeg,image/png,image/webp"
          multiple
          :disabled="uploading"
          @change="upload"
      /></label>
      <div v-if="form.photos?.length" class="photo-preview">
        <div v-for="(key, i) in form.photos" :key="key">
          <img :src="media(key)" :alt="`Фото ${i + 1}`" /><button
            type="button"
            class="icon-button"
            :aria-label="`Удалить фото ${i + 1}`"
            @click="form.photos?.splice(i, 1)"
          >
            <Icon name="close" :size="16" />
          </button>
        </div>
      </div>
      <p
        v-if="uploadError || save.error.value"
        class="inline-error"
        role="alert"
      >
        {{ uploadError || save.error.value?.message }}
      </p>
      <button class="button" :disabled="save.isPending.value || uploading">
        {{
          save.isPending.value
            ? "Сохраняем…"
            : id
              ? "Сохранить изменения"
              : "Опубликовать"
        }}
      </button>
    </form>
  </section>
</template>
