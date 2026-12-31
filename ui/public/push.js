// Makes notifications of the messages from the server (api_go/service/pushService.go).
// Part of the service worker, so plain JavaScript; tested in src/notifications/pushText.test.ts.

const PUSH_TEXTS = {
  de: {
    push_welcome: "Benachrichtigungen sind an",
    welcomeText: "So sehen Hinweise auf diesem Gerät aus.",
    club_event_created: "Neuer Termin: {name}",
    reinstated: "Findet doch statt: {name}",
    moved: "Verschoben: {name}",
    relocated: "Neuer Ort: {name}",
    club_event_cancelled: "Abgesagt: {name}",
    club_event_reminder: "Kommst du? {name}",
    message: "Neue Nachricht",
  },
  en: {
    push_welcome: "Notifications are on",
    welcomeText: "This is what they look like on this device.",
    club_event_created: "New event: {name}",
    reinstated: "Takes place after all: {name}",
    moved: "Rescheduled: {name}",
    relocated: "New location: {name}",
    club_event_cancelled: "Cancelled: {name}",
    club_event_reminder: "Will you come? {name}",
    message: "New message",
  },
};

/** Title and text for a message; times are shown as on this device. */
self.pushText = (data) => {
  const language = data.language === "de" ? "de" : "en";
  const texts = PUSH_TEXTS[language];
  if (data.type === "push_welcome") return { title: texts.push_welcome, body: texts.welcomeText };
  if (data.type === "message") return { title: data.sender || texts.message, body: data.text || "" };
  const when =
    data.start &&
    new Intl.DateTimeFormat(language, { weekday: "short", day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" }).format(new Date(data.start));
  return {
    title: (texts[data.change] || texts[data.type] || "{name}").replace("{name}", () => data.text || ""),
    body: [[when, data.location].filter(Boolean).join(" · "), data.club].filter(Boolean).join("\n"),
  };
};

/** Safari ends a subscription when a message is not shown. */
const mustShow = () => /^((?!chrome|android).)*safari/i.test(self.navigator.userAgent);

self.addEventListener("push", (event) => {
  let data = {};
  try {
    data = event.data ? event.data.json() : {};
  } catch {
    // shown without details
  }
  const show = async () => {
    const pages = await self.clients.matchAll({ type: "window", includeUncontrolled: true });
    // Whoever is looking at the app sees new messages there.
    if (data.type === "message" && !mustShow() && pages.some((page) => page.focused)) return;
    const { title, body } = self.pushText(data);
    await self.registration.showNotification(title || "SmartOrganizr", {
      body,
      icon: "/ui/icons/icon-192.png",
      lang: data.language,
      tag: data.tag,
      // A newer one about the same thing makes itself heard again.
      renotify: !!data.tag,
      data: { url: data.url || "/ui/" },
    });
  };
  event.waitUntil(show());
});

self.addEventListener("notificationclick", (event) => {
  event.notification.close();
  const target = new URL(event.notification.data?.url || "/ui/", self.location.origin);
  // Only pages of the app itself.
  const url = target.origin === self.location.origin && target.pathname.startsWith("/ui/") ? target.href : `${self.location.origin}/ui/`;
  const open = async () => {
    const [page] = await self.clients.matchAll({ type: "window" });
    if (!page) return self.clients.openWindow(url);
    await page.focus();
    return page.navigate(url);
  };
  event.waitUntil(open());
});
