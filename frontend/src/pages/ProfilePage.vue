<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { useRouter } from "vue-router";
import { api, type ProfileInput } from "../shared/api/client";
import { useMe, useMeta } from "../shared/api/queries";
import { media } from "../shared/lib/format";
import ListingCard from "../entities/listing/ui/ListingCard.vue";
const me = useMe(),
  meta = useMeta(),
  qc = useQueryClient(),
  router = useRouter();
const saved = ref(false),
  photoError = ref("");
const form = reactive<ProfileInput>({
  name: "",
  faculty_id: 1,
  student_group: "",
  bio: "",
  campus: "",
  interests: [],
  avatar_key: "",
});
watch(
  me.data,
  (u) => {
    if (u)
      Object.assign(form, {
        name: u.name,
        faculty_id: u.faculty_id,
        student_group: u.student_group,
        bio: u.bio,
        campus: u.campus,
        interests: [...u.interests],
        avatar_key: u.avatar_key,
      });
  },
  { immediate: true },
);
const mine = useQuery({
  queryKey: computed(() => ["listings", "mine", me.data.value?.id]),
  queryFn: () => api.listings({ author_id: me.data.value!.id }),
  enabled: computed(
    () =>
      !!me.data.value &&
      (!me.data.value.verification_required ||
        me.data.value.verified ||
        me.data.value.role === "admin"),
  ),
});
const save = useMutation({
  mutationFn: () => api.saveProfile(form),
  onSuccess: async () => {
    saved.value = true;
    await qc.invalidateQueries();
  },
});
const verify = useMutation({
  mutationFn: api.verify,
  onSuccess: () => qc.invalidateQueries({ queryKey: ["me"] }),
});
const exit = useMutation({
  mutationFn: api.logout,
  onSuccess: () => {
    qc.clear();
    router.push("/auth");
  },
});
async function avatar(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0];
  if (!file) return;
  photoError.value = "";
  try {
    const result = await api.upload(file);
    form.avatar_key = result.key;
  } catch (e) {
    photoError.value = (e as Error).message;
  }
}
</script>
<template>
  <section class="page">
    <template v-if="!me.data.value"
      ><h1>Твой профиль</h1>
      <p>Войди, чтобы предлагать услуги и общаться.</p>
      <RouterLink to="/auth" class="button">Войти</RouterLink></template
    ><template v-else
      ><div class="page-title">
        <h1>Мой профиль</h1>
        <button class="icon-button" aria-label="Выйти" @click="exit.mutate()">
          <Icon name="logout" />
        </button>
      </div>
      <div class="profile-heading">
        <div class="avatar">
          <img
            v-if="me.data.value.avatar_key"
            :src="media(me.data.value.avatar_key)"
            alt="Твой аватар"
          /><span v-else>{{ me.data.value.name[0] }}</span>
        </div>
        <div>
          <h2>{{ me.data.value.name }}</h2>
          <p class="rating">
            <Icon name="star" :size="16" />
            {{
              me.data.value.review_count
                ? me.data.value.rating.toFixed(1)
                : "Нет оценок"
            }}
            <RouterLink :to="`/users/${me.data.value.id}`"
              >{{ me.data.value.review_count }} отзывов</RouterLink
            >
          </p>
          <span v-if="me.data.value.verified" class="verified"
            ><Icon name="shield" :size="14" /> Студент проверен</span
          >
        </div>
      </div>
      <div
        v-if="me.data.value.verification_required && !me.data.value.verified"
        class="verification-box"
      >
        <h3>
          {{
            me.data.value.verification_status === "pending"
              ? "Заявка на проверке"
              : "Подтверди, что ты студент"
          }}
        </h3>
        <p>
          Покажи студенческий администратору при личной встрече. Фото документов
          не нужны.
        </p>
        <p
          v-if="me.data.value.verification_status === 'rejected'"
          class="inline-error"
        >
          {{ me.data.value.verification_reason }}
        </p>
        <button
          v-if="me.data.value.verification_status !== 'pending'"
          class="button"
          :disabled="verify.isPending.value"
          @click="verify.mutate()"
        >
          Отправить заявку
        </button>
        <p v-else class="small">
          Администратор подтвердит аккаунт после встречи.
        </p>
        <p v-if="verify.error.value" role="alert" class="inline-error">
          {{ verify.error.value.message }}
        </p>
      </div>
      <p v-if="!me.data.value.verification_required" class="muted small">
        Проверка студентов пока отключена.
      </p>
      <RouterLink
        v-if="me.data.value.role === 'admin'"
        class="admin-link"
        to="/admin"
        ><Icon name="shield" /> Проверка студентов <Icon name="arrow"
      /></RouterLink>
      <form class="form" @submit.prevent="save.mutate()">
        <label
          >Имя и фамилия<input
            v-model="form.name"
            required
            minlength="2"
            maxlength="80" /></label
        ><label
          >Email<input
            :value="me.data.value.email"
            type="email"
            disabled /></label
        ><label
          >Факультет<select v-model="form.faculty_id">
            <option
              v-for="f in meta.data.value?.faculties"
              :key="f.id"
              :value="f.id"
            >
              {{ f.name }}
            </option>
          </select></label
        ><label
          >Группа<input
            v-model="form.student_group"
            required
            maxlength="40" /></label
        ><label
          >Предпочитаемый корпус<input
            v-model="form.campus"
            maxlength="100"
            placeholder="Например, Главный корпус" /></label
        ><label
          >О себе<textarea
            v-model="form.bio"
            rows="3"
            maxlength="2000"
            placeholder="Что умеешь и чему хочешь научиться?"
          ></textarea></label
        ><label
          v-if="!me.data.value.verification_required || me.data.value.verified"
          >Фотография профиля<input
            type="file"
            accept="image/jpeg,image/png,image/webp"
            @change="avatar"
        /></label>
        <p v-if="photoError" class="inline-error">{{ photoError }}</p>
        <fieldset>
          <legend>Что тебе интересно?</legend>
          <p class="muted small">Используем для рекомендаций</p>
          <div class="interest-list">
            <label
              v-for="c in meta.data.value?.categories"
              :key="c.id"
              class="check-chip"
              ><input
                v-model="form.interests"
                type="checkbox"
                :value="c.id"
              />{{ c.name }}</label
            >
          </div>
        </fieldset>
        <p v-if="save.error.value" class="inline-error" role="alert">
          {{ save.error.value.message }}
        </p>
        <p v-if="saved" class="success" role="status">Профиль сохранён</p>
        <button class="button" :disabled="save.isPending.value">
          {{ save.isPending.value ? "Сохраняем…" : "Сохранить профиль" }}
        </button>
      </form>
      <template
        v-if="
          !me.data.value.verification_required ||
          me.data.value.verified ||
          me.data.value.role === 'admin'
        "
        ><h2 class="section-heading">Мои объявления</h2>
        <AsyncState
          :loading="mine.isPending.value"
          :error="mine.error.value"
          :empty="!mine.data.value?.items.length"
          message="Расскажи, что ты умеешь"
          @retry="mine.refetch()" /><RouterLink
          to="/listings/new"
          class="button secondary"
          >Создать объявление</RouterLink
        >
        <div class="listing-grid">
          <ListingCard
            v-for="item in mine.data.value?.items"
            :key="item.id"
            :item="item"
          /></div></template
    ></template>
  </section>
</template>
