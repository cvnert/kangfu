import { computed, nextTick, ref } from "vue";
import { api, errorText } from "./api";
import { localId } from "./format";
import type { Guidance, Message } from "./types";

interface Reply {
  message: Message;
  question_id?: string;
  guidance: Guidance | null;
}

export function useInquiryTurn(history: () => Message[]) {
  const input = ref("");
  const family = ref(false);
  const error = ref("");
  const scroll = ref<HTMLElement>();
  const pending = ref<Message>();
  const sending = ref(false);
  const visibleMessages = computed(() =>
    pending.value ? [...history(), pending.value] : history(),
  );
  let retry:
    { id: string; text: string; session: string; length: number } | undefined;

  async function scrollToEnd() {
    await nextTick();
    const node = scroll.value;
    if (node) node.scrollTo({ top: node.scrollHeight, behavior: "instant" });
  }

  function resetTurn() {
    input.value = "";
    error.value = "";
    retry = undefined;
  }

  async function sendTurn(
    caseId: string,
    session: string,
    onStart?: (id: string) => void,
  ) {
    const raw = input.value.trim();
    const text = family.value && raw ? "【问家属】" + raw : raw;
    if (!text || sending.value || (!session && !onStart)) return;
    const messages = history();
    const turn =
      retry?.text === text && retry.session === session
        ? retry
        : { id: localId("turn"), text, session, length: messages.length };
    // A restored session may already contain a question saved before a failed reply.
    const saved = messages[turn.length];
    const restored = saved?.role === "user" && saved.text === text;
    const question = { id: turn.id, role: "user", text };
    sending.value = true;
    pending.value = restored ? undefined : question;
    input.value = "";
    error.value = "";
    void scrollToEnd();
    try {
      if (!turn.session && onStart) {
        const result = await api<{ id: string }>(
          "/v1/student/inquiry/sessions",
          "POST",
          { case_id: caseId },
        );
        turn.session = result.id;
        onStart(result.id);
      }
      const result = await api<Reply>("/v1/student/inquiry/messages", "POST", {
        case_id: caseId,
        session_id: turn.session,
        request_id: turn.id,
        message: text,
      });
      if (
        !restored &&
        !messages.some((m) => m.id && m.id === result.question_id)
      ) {
        messages.push({ ...question, id: result.question_id ?? turn.id });
      }
      if (!messages.some((m) => m.id && m.id === result.message.id))
        messages.push(result.message);
      retry = undefined;
      return result;
    } catch (failure) {
      retry = turn;
      input.value = raw;
      error.value = errorText(failure);
    } finally {
      pending.value = undefined;
      sending.value = false;
      void scrollToEnd();
    }
  }
  return {
    input,
    family,
    error,
    scroll,
    sending,
    visibleMessages,
    sendTurn,
    resetTurn,
    scrollToEnd,
  };
}
