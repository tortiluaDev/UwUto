<script setup lang="ts">
import { computed, ref, watch, nextTick } from "vue";
import { useRoute } from "vue-router";
import { useQuery, useMutation, useQueryClient } from "@tanstack/vue-query";
import { api } from "../shared/api/client";
import { useMe } from "../shared/api/queries";
import { useChatRealtime } from "../features/chat/model/realtime";
const route = useRoute(),
  me = useMe(),
  qc = useQueryClient();
const realtime = useChatRealtime();
const readError = ref("");
const id = computed(() => Number(route.params.id) || 0);
const body = ref(""),
  reviewOpen = ref(false),
  rating = ref(5),
  reviewBody = ref(""),
  messageList = ref<HTMLElement>();
const conversations = useQuery({
  queryKey: ["conversations"],
  queryFn: api.conversations,
});
const current = computed(() =>
  conversations.data.value?.find((c) => c.id === id.value),
);
const messages = useQuery({
  queryKey: computed(() => ["messages", id.value]),
  queryFn: () => realtime.history(id.value),
  enabled: computed(() => !!id.value),
  staleTime: 0,
  refetchOnMount: "always",
});
watch(
  () => messages.data.value?.length,
  async () => {
    await nextTick();
    messageList.value?.scrollTo({
      top: messageList.value.scrollHeight,
      behavior: "smooth",
    });
  },
);
watch(id, () => {
  body.value = "";
  reviewOpen.value = false;
});
const send = useMutation({
  mutationFn: ({
    conversationId,
    text,
  }: {
    conversationId: number;
    text: string;
  }) => realtime.send(conversationId, text),
  onSuccess: (_, sent) => {
    if (id.value === sent.conversationId && body.value.trim() === sent.text)
      body.value = "";
  },
});
const review = useMutation({
  mutationFn: () => api.review(id.value, rating.value, reviewBody.value),
  onSuccess: async () => {
    reviewOpen.value = false;
    reviewBody.value = "";
    await qc.invalidateQueries();
  },
});
watch(
  [
    () => messages.data.value,
    () => messages.isFetching.value,
    id,
    realtime.connected,
    realtime.visible,
  ],
  async () => {
    if (
      !realtime.connected.value ||
      !realtime.visible.value ||
      !id.value ||
      messages.isFetching.value
    )
      return;
    await nextTick();
    const shown = messages.data.value || [];
    const unread = shown.filter(
      (message) => message.sender_id !== me.data.value?.id && !message.read_at,
    );
    if (!unread.length) return;
    try {
      await realtime.markRead(
        id.value,
        Math.max(...shown.map((message) => message.id)),
      );
      readError.value = "";
    } catch (error) {
      readError.value = (error as Error).message;
    }
  },
  { flush: "post" },
);
const connectionLabel = computed(
  () =>
    ({
      connected: "На связи",
      connecting: "Подключаем чат…",
      reconnecting: "Восстанавливаем соединение…",
      offline: "Нет соединения",
    })[realtime.status.value],
);
const time = (s: string) =>
  new Intl.DateTimeFormat("ru-RU", {
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(s));
</script>
<template>
  <section class="page chats" :class="{ 'active-chat': !!id }">
    <template v-if="!id"
      ><h1>Сообщения</h1>
      <p class="muted">От знакомства до общей идеи — один диалог.</p>
      <p class="connection-status" role="status">{{ connectionLabel }}</p>
      <AsyncState
        :loading="conversations.isPending.value"
        :error="conversations.error.value"
        :empty="!conversations.data.value?.length"
        message="Познакомься с кем-то из своих"
        action="Открой объявление и нажми «Написать студенту»."
        @retry="conversations.refetch()"
      /><RouterLink
        v-for="c in conversations.data.value"
        :key="c.id"
        :to="`/chats/${c.id}`"
        class="conversation"
        ><span class="avatar small-avatar">{{ c.other_user_name[0] }}</span>
        <div>
          <strong>{{ c.other_user_name }}</strong
          ><span class="conversation-title">{{ c.listing_title }}</span>
          <p>{{ c.last_message || "Начните знакомство" }}</p>
        </div>
        <b v-if="c.unread_count" class="unread">{{
          c.unread_count
        }}</b></RouterLink
      ></template
    ><template v-else
      ><RouterLink to="/chats" class="back-link"
        ><Icon name="back" /> Все сообщения</RouterLink
      >
      <div class="chat-heading">
        <RouterLink v-if="current" :to="`/users/${current.other_user_id}`"
          ><h2>{{ current.other_user_name }}</h2></RouterLink
        ><RouterLink
          v-if="current"
          :to="`/listings/${current.listing_id}`"
          class="muted small"
          >{{ current.listing_title }}</RouterLink
        >
      </div>
      <div class="chat-tip">
        <Icon name="pin" :size="17" /><span
          >Договоритесь о встрече в знакомом корпусе ДГТУ.</span
        >
      </div>
      <div
        ref="messageList"
        class="messages"
        aria-live="polite"
        aria-label="Переписка"
      >
        <AsyncState
          :loading="messages.isPending.value"
          :error="messages.error.value"
          @retry="messages.refetch()"
        />
        <p
          v-if="!messages.isPending.value && !messages.data.value?.length"
          class="muted small centered"
        >
          Поздоровайся и расскажи, чем заинтересовала услуга.
        </p>
        <div
          v-for="m in messages.data.value"
          :key="m.id"
          class="message"
          :class="{ mine: m.sender_id === me.data.value?.id }"
        >
          <p>{{ m.body }}</p>
          <span
            >{{ time(m.created_at)
            }}<span v-if="m.sender_id === me.data.value?.id">
              {{ m.read_at ? "✓✓" : "✓" }}</span
            ></span
          >
        </div>
      </div>
      <div class="chat-composer">
        <p
          class="connection-status"
          :class="{ offline: !realtime.connected.value }"
          role="status"
        >
          {{ connectionLabel }}
        </p>
        <form
          class="message-form"
          @submit.prevent="
            send.mutate({ conversationId: id, text: body.trim() })
          "
        >
          <textarea
            v-model="body"
            required
            maxlength="4000"
            rows="1"
            aria-label="Сообщение"
            placeholder="Написать сообщение…"
          ></textarea
          ><button
            class="button"
            :disabled="
              !body.trim() || send.isPending.value || !realtime.connected.value
            "
            aria-label="Отправить"
          >
            <Icon name="send" />
          </button>
        </form>
        <p v-if="send.error.value" class="inline-error" role="alert">
          {{ send.error.value.message }}
        </p>
        <p v-if="readError" class="inline-error" role="alert">
          {{ readError }}
        </p>
        <button
          v-if="current?.can_review && !current.reviewed"
          class="button secondary"
          @click="reviewOpen = !reviewOpen"
        >
          Оставить отзыв
        </button>
        <p v-else-if="current?.reviewed" class="small success">
          Твой отзыв опубликован
        </p>
        <p v-else class="small muted">
          Отзыв будет доступен после ответа собеседника.
        </p>
        <form
          v-if="reviewOpen"
          class="form review-form"
          @submit.prevent="review.mutate()"
        >
          <h3>Как прошло общение?</h3>
          <p class="small muted">
            Переписка подтверждает контакт, но не выполнение услуги.
          </p>
          <label
            >Оценка<select v-model.number="rating">
              <option v-for="n in 5" :key="n" :value="n">{{ n }} из 5</option>
            </select></label
          ><label
            >Отзыв<textarea
              v-model="reviewBody"
              rows="3"
              required
              minlength="3"
              maxlength="2000"
              placeholder="Расскажи о своём опыте"
            ></textarea>
          </label>
          <p v-if="review.error.value" class="inline-error" role="alert">
            {{ review.error.value.message }}
          </p>
          <button class="button" :disabled="review.isPending.value">
            Опубликовать отзыв
          </button>
        </form>
      </div></template
    >
  </section>
</template>
