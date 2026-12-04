<script setup lang="ts">
import { reactive, ref } from "vue";
import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { useRouter } from "vue-router";
import { api } from "../shared/api/client";
import { useMeta } from "../shared/api/queries";
const mode = ref("login");
const meta = useMeta();
const qc = useQueryClient();
const router = useRouter();
const form = reactive({
  name: "",
  email: "",
  password: "",
  faculty_id: 1,
  student_group: "",
});
const submit = useMutation({
  mutationFn: () =>
    mode.value === "login"
      ? api.login({ email: form.email, password: form.password })
      : api.register(form),
  onSuccess: async () => {
    await qc.invalidateQueries();
    router.push("/profile");
  },
});
</script>
<template>
  <section class="page">
    <RouterLink to="/" class="back-link"
      ><Icon name="back" /> На главную</RouterLink
    >
    <h1>{{ mode === "login" ? "С возвращением!" : "Давай знакомиться" }}</h1>
    <p class="muted">Твои навыки могут пригодиться кому-то рядом.</p>
    <div class="segmented wide">
      <button
        :class="{ active: mode === 'login' }"
        @click="
          mode = 'login';
          submit.reset();
        "
      >
        Вход</button
      ><button
        :class="{ active: mode === 'register' }"
        @click="
          mode = 'register';
          submit.reset();
        "
      >
        Регистрация
      </button>
    </div>
    <form class="form" @submit.prevent="submit.mutate()">
      <label v-if="mode === 'register'"
        >Имя и фамилия<input
          v-model="form.name"
          required
          minlength="2"
          maxlength="80"
          autocomplete="name"
          placeholder="Как тебя зовут?" /></label
      ><label
        >Email<input
          v-model.trim="form.email"
          required
          type="email"
          autocomplete="email"
          maxlength="254"
          placeholder="you@example.ru" /></label
      ><label
        >Пароль<input
          v-model="form.password"
          required
          type="password"
          :minlength="mode === 'register' ? 10 : 1"
          maxlength="72"
          :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
          placeholder="Не меньше 10 символов" /></label
      ><template v-if="mode === 'register'"
        ><label
          >Факультет<select v-model="form.faculty_id" required>
            <option
              v-for="f in meta.data.value?.faculties"
              :key="f.id"
              :value="f.id"
            >
              {{ f.name }}
            </option>
          </select></label
        ><label
          >Учебная группа<input
            v-model="form.student_group"
            required
            maxlength="40"
            placeholder="Например, ИВТ-21"
        /></label>
        <p v-if="meta.data.value?.verification_required" class="small muted">
          После регистрации нужно показать студенческий администратору при
          личной встрече.
        </p></template
      >
      <p v-if="submit.error.value" class="inline-error" role="alert">
        {{ submit.error.value.message }}
      </p>
      <button class="button" :disabled="submit.isPending.value">
        {{
          submit.isPending.value
            ? "Подожди…"
            : mode === "login"
              ? "Войти"
              : "Создать аккаунт"
        }}
      </button>
    </form>
  </section>
</template>
