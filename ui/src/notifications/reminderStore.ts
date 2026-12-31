import { useSyncExternalStore } from "react";

// In-app notes about an event ("please answer", "somebody conducts") pushed over the
// notification stream. Kept outside React so the SSE handler can raise them and the toast
// can render them.

type EventNote = { clubId: string; eventId: string; summary: string };
export type EventReminder = EventNote & { kind: "answer" | "conducting" };

let current: EventReminder | null = null;
const listeners = new Set<() => void>();

function subscribe(callback: () => void): () => void {
  listeners.add(callback);
  return () => {
    listeners.delete(callback);
  };
}

const emit = () => listeners.forEach((listener) => listener());

const show = (reminder: EventReminder) => {
  current = reminder;
  emit();
};

export const showEventReminder = (note: EventNote): void => show({ ...note, kind: "answer" });
export const showConducting = (note: EventNote): void => show({ ...note, kind: "conducting" });

export function dismissEventReminder(): void {
  current = null;
  emit();
}

export function useEventReminder(): EventReminder | null {
  return useSyncExternalStore(subscribe, () => current, () => null);
}
