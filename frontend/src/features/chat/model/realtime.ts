import {
  computed,
  inject,
  onScopeDispose,
  provide,
  readonly,
  ref,
  watch,
  type InjectionKey,
  type Ref,
} from "vue";
import { useQueryClient } from "@tanstack/vue-query";
import { api } from "../../../shared/api/client";
import type { Message, User } from "../../../shared/api/models";
import {
  ChatSocket,
  type ChatEvent,
  type ChatStatus,
} from "../../../shared/api/chatSocket";

const realtimeKey: InjectionKey<ReturnType<typeof createRealtime>> =
  Symbol("chat-realtime");

type Receipt = { reader_id: number; through_id: number; read_at: string };

export function provideChatRealtime(
  user: Ref<User | null | undefined>,
  activeId: Ref<number>,
) {
  const realtime = createRealtime(user, activeId);
  provide(realtimeKey, realtime);
  return realtime;
}

export function useChatRealtime() {
  const realtime = inject(realtimeKey);
  if (!realtime) throw new Error("Chat realtime provider is missing");
  return realtime;
}

function createRealtime(
  user: Ref<User | null | undefined>,
  activeId: Ref<number>,
) {
  const qc = useQueryClient();
  const status = ref<ChatStatus>("offline");
  const visible = ref(document.visibilityState === "visible");
  const receipts = new Map<number, Receipt>();
  const readThrough = new Map<number, number>();
  const reading = new Map<number, Promise<void>>();

  function mergeMessages(id: number, incoming: Message[]) {
    const current = qc.getQueryData<Message[]>(["messages", id]) || [];
    const messages = new Map(current.map((message) => [message.id, message]));
    for (const message of incoming) {
      const old = messages.get(message.id);
      messages.set(message.id, {
        ...message,
        read_at: old?.read_at || message.read_at,
      });
    }
    const receipt = receipts.get(id);
    return [...messages.values()]
      .sort((a, b) => a.id - b.id)
      .map((message) => {
        if (
          receipt &&
          receipt.reader_id !== user.value?.id &&
          message.sender_id === user.value?.id &&
          message.id <= receipt.through_id
        ) {
          return { ...message, read_at: message.read_at || receipt.read_at };
        }
        return message;
      });
  }

  function append(message: Message) {
    qc.setQueryData<Message[]>(
      ["messages", message.conversation_id],
      mergeMessages(message.conversation_id, [message]),
    );
  }

  async function history(id: number) {
    const history = await api.messages(id);
    // Read the current cache AFTER HTTP completes: live messages/receipts win races.
    return mergeMessages(id, history);
  }

  function onEvent(event: ChatEvent) {
    switch (event.type) {
      case "ready":
        readThrough.clear();
        void qc.invalidateQueries({ queryKey: ["conversations"] });
        if (activeId.value)
          void qc.invalidateQueries({ queryKey: ["messages", activeId.value] });
        break;
      case "message.created":
        append(event.message);
        void qc.invalidateQueries({ queryKey: ["conversations"] });
        break;
      case "ack":
        if (event.message) append(event.message);
        break;
      case "messages.read": {
        const receipt = receipts.get(event.conversation_id);
        if (event.reader_id !== user.value?.id) {
          if (!receipt || receipt.through_id <= event.through_id)
            receipts.set(event.conversation_id, event);
          qc.setQueryData<Message[]>(
            ["messages", event.conversation_id],
            (old) =>
              old ? mergeMessages(event.conversation_id, old) : undefined,
          );
        }
        void qc.invalidateQueries({ queryKey: ["conversations"] });
        break;
      }
      case "conversations.changed":
        void qc.invalidateQueries({ queryKey: ["conversations"] });
        break;
    }
  }

  const transport = new ChatSocket(onEvent, (value) => {
    status.value = value;
    if (value === "reconnecting")
      void qc.invalidateQueries({ queryKey: ["me"] });
  });
  const connected = computed(() => status.value === "connected");

  async function send(id: number, body: string) {
    const response = await transport.request({
      type: "message.send",
      conversation_id: id,
      body,
    });
    if (response.message) append(response.message);
    return response.message;
  }

  async function markRead(id: number, throughId: number): Promise<void> {
    if (
      !connected.value ||
      !visible.value ||
      activeId.value !== id ||
      !throughId ||
      (readThrough.get(id) || 0) >= throughId
    )
      return;
    const inFlight = reading.get(id);
    if (inFlight) {
      await inFlight;
      return markRead(id, throughId);
    }
    const promise = transport
      .request({
        type: "messages.read",
        conversation_id: id,
        through_id: throughId,
      })
      .then(() => {
        readThrough.set(id, Math.max(readThrough.get(id) || 0, throughId));
      });
    reading.set(id, promise);
    try {
      await promise;
    } finally {
      reading.delete(id);
    }
  }

  function visibility() {
    visible.value = document.visibilityState === "visible";
  }
  document.addEventListener("visibilitychange", visibility);

  watch(
    () =>
      user.value &&
      (!user.value.verification_required ||
        user.value.verified ||
        user.value.role === "admin")
        ? user.value.id
        : null,
    (id, oldId) => {
      transport.disconnect();
      receipts.clear();
      readThrough.clear();
      reading.clear();
      if (oldId) {
        void qc.cancelQueries({ queryKey: ["messages"] });
        void qc.cancelQueries({ queryKey: ["conversations"] });
        qc.removeQueries({ queryKey: ["messages"] });
        qc.removeQueries({ queryKey: ["conversations"] });
      }
      if (id) transport.connect();
    },
    { immediate: true, flush: "sync" },
  );

  onScopeDispose(() => {
    transport.disconnect();
    document.removeEventListener("visibilitychange", visibility);
  });

  return {
    status: readonly(status),
    connected,
    visible: readonly(visible),
    history,
    send,
    markRead,
  };
}
