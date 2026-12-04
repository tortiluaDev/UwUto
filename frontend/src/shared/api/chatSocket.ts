import type { Message } from "./models";

export type ChatStatus =
  | "connecting"
  | "connected"
  | "reconnecting"
  | "offline";
export type ChatEvent =
  | { type: "ready" }
  | { type: "ack"; request_id: string; message?: Message }
  | { type: "error"; request_id?: string; code: string; error: string }
  | { type: "message.created"; message: Message }
  | {
      type: "messages.read";
      conversation_id: number;
      reader_id: number;
      through_id: number;
      read_at: string;
    }
  | { type: "conversations.changed" };

type Command =
  | { type: "message.send"; conversation_id: number; body: string }
  | { type: "messages.read"; conversation_id: number; through_id: number };
type Pending = {
  resolve: (event: Extract<ChatEvent, { type: "ack" }>) => void;
  reject: (error: Error) => void;
  timeout: ReturnType<typeof setTimeout>;
};

// Transport only: no server-state copies and no retry of unacknowledged sends.
export class ChatSocket {
  private socket?: WebSocket;
  private pending = new Map<string, Pending>();
  private retry?: ReturnType<typeof setTimeout>;
  private attempt = 0;
  private stopped = true;
  private ready = false;

  constructor(
    private onEvent: (event: ChatEvent) => void,
    private onStatus: (status: ChatStatus) => void,
  ) {}

  connect() {
    if (!this.stopped) return;
    this.stopped = false;
    window.addEventListener("online", this.online);
    window.addEventListener("offline", this.offline);
    this.open();
  }

  disconnect() {
    this.stopped = true;
    this.ready = false;
    clearTimeout(this.retry);
    window.removeEventListener("online", this.online);
    window.removeEventListener("offline", this.offline);
    const socket = this.socket;
    this.socket = undefined;
    socket?.close(1000, "session ended");
    this.rejectPending("Соединение закрыто. Сообщение не отправлено повторно.");
    this.onStatus("offline");
  }

  request(command: Command) {
    return new Promise<Extract<ChatEvent, { type: "ack" }>>(
      (resolve, reject) => {
        if (!this.ready || this.socket?.readyState !== WebSocket.OPEN) {
          reject(
            new Error("Нет соединения. Дождись подключения и отправь ещё раз."),
          );
          return;
        }
        if (this.pending.size >= 16) {
          reject(new Error("Подожди подтверждения предыдущих действий."));
          return;
        }
        const request_id = crypto.randomUUID();
        const timeout = setTimeout(() => {
          this.pending.delete(request_id);
          reject(
            new Error(
              "Подтверждение не получено. Проверь историю перед повторной отправкой.",
            ),
          );
        }, 12000);
        this.pending.set(request_id, { resolve, reject, timeout });
        try {
          this.socket.send(JSON.stringify({ ...command, request_id }));
        } catch {
          clearTimeout(timeout);
          this.pending.delete(request_id);
          reject(new Error("Не удалось отправить. Текст сохранён."));
        }
      },
    );
  }

  private online = () => {
    clearTimeout(this.retry);
    if (!this.stopped && !this.socket) this.open();
  };

  private offline = () => {
    this.onStatus("offline");
    this.socket?.close();
  };

  private open() {
    if (this.stopped) return;
    if (!navigator.onLine) {
      this.onStatus("offline");
      return;
    }
    this.onStatus(this.attempt ? "reconnecting" : "connecting");
    const url = new URL("/api/chat/ws", window.location.href);
    url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
    const socket = new WebSocket(url);
    this.socket = socket;
    socket.onmessage = ({ data }) => {
      if (this.socket !== socket || typeof data !== "string") return;
      let event: ChatEvent;
      try {
        event = JSON.parse(data);
      } catch {
        return;
      }
      if (event.type === "ready") {
        this.ready = true;
        this.attempt = 0;
        this.onStatus("connected");
      }
      if (event.type === "ack" || event.type === "error") {
        const item = event.request_id && this.pending.get(event.request_id);
        if (item) {
          clearTimeout(item.timeout);
          this.pending.delete(event.request_id!);
          if (event.type === "ack") item.resolve(event);
          else item.reject(new Error(event.error));
        }
      }
      this.onEvent(event);
    };
    socket.onclose = () => {
      if (this.socket !== socket) return;
      this.socket = undefined;
      this.ready = false;
      this.rejectPending(
        "Соединение прервано. Проверь историю перед повторной отправкой.",
      );
      if (this.stopped) return;
      this.attempt++;
      this.onStatus(navigator.onLine ? "reconnecting" : "offline");
      this.retry = setTimeout(
        () => this.open(),
        Math.min(15000, 800 * 2 ** Math.min(this.attempt, 4)),
      );
    };
    socket.onerror = () => socket.close();
  }

  private rejectPending(message: string) {
    for (const item of this.pending.values()) {
      clearTimeout(item.timeout);
      item.reject(new Error(message));
    }
    this.pending.clear();
  }
}
