<script setup lang="ts">
import { ref } from "vue";
import { useQuery, useMutation, useQueryClient } from "@tanstack/vue-query";
import { api } from "../shared/api/client";
import { useMe, useMeta } from "../shared/api/queries";
import { date } from "../shared/lib/format";
const me = useMe(),
  meta = useMeta(),
  qc = useQueryClient(),
  reason = ref("");
const query = useQuery({
  queryKey: ["verifications"],
  queryFn: api.verifications,
});
const decide = useMutation({
  mutationFn: ({ id, approve }: { id: number; approve: boolean }) =>
    api.decide(id, approve, reason.value),
  onSuccess: () => qc.invalidateQueries({ queryKey: ["verifications"] }),
});
</script>
<template>
  <section class="page">
    <RouterLink to="/profile" class="back-link"
      ><Icon name="back" /> Профиль</RouterLink
    >
    <h1>Проверка студентов</h1>
    <template v-if="me.data.value?.role === 'admin'"
      ><p class="muted">
        Подтверждай аккаунт только после очной проверки действующего
        студенческого.
      </p>
      <AsyncState
        :loading="query.isPending.value"
        :error="query.error.value"
        :empty="!query.data.value?.length"
        message="Заявок на проверку нет"
        @retry="query.refetch()"
      /><label v-if="query.data.value?.length"
        >Причина отказа<input
          v-model="reason"
          maxlength="500"
          placeholder="Заполни перед отказом"
      /></label>
      <p v-if="decide.error.value" class="inline-error" role="alert">
        {{ decide.error.value.message }}
      </p>
      <article
        v-for="v in query.data.value"
        :key="v.id"
        class="verification-card"
      >
        <h2>{{ v.name }}</h2>
        <p>{{ v.email }}</p>
        <p>
          {{
            meta.data.value?.faculties.find((f) => f.id === v.faculty_id)?.name
          }}, {{ v.student_group }}
        </p>
        <p class="muted small">Заявка от {{ date(v.created_at) }}</p>
        <div class="button-row">
          <button
            class="button"
            :disabled="decide.isPending.value"
            @click="decide.mutate({ id: v.id, approve: true })"
          >
            Подтвердить</button
          ><button
            class="button secondary"
            :disabled="decide.isPending.value || !reason.trim()"
            @click="decide.mutate({ id: v.id, approve: false })"
          >
            Отказать
          </button>
        </div>
      </article></template
    >
    <p v-else class="inline-error">Эта страница доступна администратору.</p>
  </section>
</template>
