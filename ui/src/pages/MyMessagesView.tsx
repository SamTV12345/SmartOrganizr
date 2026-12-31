import { FC, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useSearchParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { http as axios } from "@/src/api/client";
import { apiURL } from "@/src/Keycloak";
import { useKeycloak } from "@/src/Keycloak/useKeycloak";
import { Club } from "@/src/models/Club";
import { ClubChatCreated, ClubChatMessage, ClubChatSummary, ClubMessageCandidate } from "@/src/models/ClubMessage";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";
import { useDateFormat } from "@/src/hooks/useDateFormat";

const MESSAGE_PAGE_SIZE = 50;

export const MyMessagesView: FC = () => {
    const { t } = useTranslation();
    const { formatDateTime } = useDateFormat();
    const user = useKeycloak();
    const queryClient = useQueryClient();
    const [searchParams, setSearchParams] = useSearchParams();
    const [selectedClubId, setSelectedClubId] = useState(searchParams.get("clubId") ?? "");
    const [activeChatId, setActiveChatId] = useState("");
    const [newChatRecipient, setNewChatRecipient] = useState("");
    const [newChatContent, setNewChatContent] = useState("");
    const [chatContent, setChatContent] = useState("");
    // Messages arrive page by page now; older ones are prepended on demand.
    const [olderMessages, setOlderMessages] = useState<ClubChatMessage[]>([]);
    const [reachedStart, setReachedStart] = useState(false);
    const [loadingOlder, setLoadingOlder] = useState(false);
    const bottomRef = useRef<HTMLDivElement>(null);

    const { data: clubsData } = useQuery({
        queryKey: ["clubs"],
        queryFn: async () => axios.get<Club[]>(`${apiURL}/v1/clubs/${user.subject}`),
    });

    const clubs = clubsData?.data ?? [];
    const selectedClub = useMemo(() => clubs.find((club) => club.id === selectedClubId), [clubs, selectedClubId]);
    const messagingAllowed = selectedClub?.members_can_send_messages ?? false;

    useEffect(() => {
        if (selectedClubId) {
            return;
        }
        if (clubs.length === 0) {
            return;
        }
        const fromURL = searchParams.get("clubId");
        if (fromURL && clubs.some((club) => club.id === fromURL)) {
            setSelectedClubId(fromURL);
            return;
        }
        setSelectedClubId(clubs[0].id);
    }, [clubs, searchParams, selectedClubId]);

    useEffect(() => {
        if (selectedClubId) {
            setSearchParams({ clubId: selectedClubId });
        }
    }, [selectedClubId, setSearchParams]);

    const { data: candidatesData, refetch: refetchCandidates } = useQuery({
        queryKey: ["club-message-candidates", selectedClubId],
        queryFn: async () => axios.get<ClubMessageCandidate[]>(`${apiURL}/v1/clubs/${selectedClubId}/messages/candidates`),
        enabled: !!selectedClubId && messagingAllowed,
    });

    const { data: chatsData, refetch: refetchChats } = useQuery({
        queryKey: ["club-chats", selectedClubId],
        queryFn: async () => axios.get<ClubChatSummary[]>(`${apiURL}/v1/clubs/${selectedClubId}/messages/chats`),
        enabled: !!selectedClubId && messagingAllowed,
    });

    const chats = chatsData?.data ?? [];

    useEffect(() => {
        if (chats.length === 0) {
            setActiveChatId("");
            return;
        }
        if (!activeChatId || !chats.some((chat) => chat.chat_id === activeChatId)) {
            setActiveChatId(chats[0].chat_id);
        }
    }, [activeChatId, chats]);

    const { data: chatMessagesData, refetch: refetchMessages } = useQuery({
        queryKey: ["club-chat-messages", selectedClubId, activeChatId],
        queryFn: async () =>
            axios.get<ClubChatMessage[]>(
                `${apiURL}/v1/clubs/${selectedClubId}/messages/chats/${activeChatId}`,
                { params: { limit: MESSAGE_PAGE_SIZE } }
            ),
        enabled: !!selectedClubId && !!activeChatId && messagingAllowed,
    });

    const latestMessages = chatMessagesData?.data ?? [];
    const messages = [...olderMessages, ...latestMessages];

    // A different chat starts from its newest page again.
    useEffect(() => {
        setOlderMessages([]);
        setReachedStart(false);
    }, [activeChatId, selectedClubId]);

    // Follow the conversation, including messages that arrive via SSE.
    useEffect(() => {
        bottomRef.current?.scrollIntoView({ block: "end" });
    }, [activeChatId, latestMessages.length]);

    const loadOlder = async () => {
        const oldest = messages[0];
        if (!oldest?.created_at || loadingOlder) return;
        setLoadingOlder(true);
        try {
            const response = await axios.get<ClubChatMessage[]>(
                `${apiURL}/v1/clubs/${selectedClubId}/messages/chats/${activeChatId}`,
                { params: { limit: MESSAGE_PAGE_SIZE, before: oldest.created_at } }
            );
            const page = response.data ?? [];
            if (page.length < MESSAGE_PAGE_SIZE) {
                setReachedStart(true);
            }
            setOlderMessages((prev) => [...page, ...prev]);
        } finally {
            setLoadingOlder(false);
        }
    };

    useEffect(() => {
        if (!selectedClubId || !activeChatId || !messagingAllowed) {
            return;
        }
        axios
            .patch(`${apiURL}/v1/clubs/${selectedClubId}/messages/chats/${activeChatId}/read`)
            .then(() => {
                queryClient.invalidateQueries({ queryKey: ["unread-summary"] });
                return refetchChats();
            })
            .catch(() => {});
    }, [selectedClubId, activeChatId, messagingAllowed]);

    const createChatMutation = useMutation({
        mutationFn: async (payload: { recipientUserId: string; content: string }) =>
            axios.post<ClubChatCreated>(`${apiURL}/v1/clubs/${selectedClubId}/messages/chats`, {
                recipient_user_id: payload.recipientUserId,
                content: payload.content,
            }),
        onSuccess: async (response) => {
            setNewChatContent("");
            setNewChatRecipient("");
            await Promise.all([refetchChats(), refetchCandidates()]);
            setActiveChatId(response.data.chat_id);
            await refetchMessages();
        },
    });

    const postMessageMutation = useMutation({
        mutationFn: async (payload: { content: string }) =>
            axios.post(`${apiURL}/v1/clubs/${selectedClubId}/messages/chats/${activeChatId}`, payload),
        onSuccess: async () => {
            setChatContent("");
            await Promise.all([refetchMessages(), refetchChats()]);
        },
    });

    const onCreateChat = () => {
        if (!newChatRecipient) return;
        createChatMutation.mutate({ recipientUserId: newChatRecipient, content: newChatContent.trim() });
    };

    const onSendMessage = () => {
        const content = chatContent.trim();
        if (!activeChatId || content.length === 0) return;
        postMessageMutation.mutate({ content });
    };

    return (
        <div className="mx-auto w-full max-w-6xl space-y-6 px-4 py-6 md:px-8 md:py-9">
            <header>
                <h1 className="text-3xl font-bold md:text-4xl">{t("messages.title")}</h1>
                <p className="text-muted-foreground mt-1">{t("messages.subtitle")}</p>
            </header>
                <div className="grid max-w-md gap-3">
                    <div className="grid gap-2">
                        <Label htmlFor="messages-club-select">{t("messages.club")}</Label>
                        <Select value={selectedClubId} items={clubs.map((entry) => ({ value: entry.id, label: entry.name }))} onValueChange={(value) => setSelectedClubId(value ?? "")}>
                            <SelectTrigger id="messages-club-select">
                                <SelectValue placeholder={t("messages.clubPlaceholder")} />
                            </SelectTrigger>
                            <SelectContent>
                                {clubs.map((club) => (
                                    <SelectItem key={club.id} value={club.id}>
                                        {club.name}
                                    </SelectItem>
                                ))}
                            </SelectContent>
                        </Select>
                    </div>
                    {!messagingAllowed && selectedClub && (
                        <p className="rounded-md border bg-muted/40 p-3 text-sm text-muted-foreground">
                            {t("messaging-disabled")}
                        </p>
                    )}
                </div>

            {messagingAllowed && selectedClub && (
                <div className="grid gap-4 lg:grid-cols-[20rem_minmax(0,1fr)]">
                    <Card className="order-3 lg:col-start-1">
                        <CardHeader>
                            <CardTitle>{t("messages.newChat")}</CardTitle>
                            <CardDescription>{t("messages.newChatHint")}</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-3">
                            <div className="grid gap-2">
                                <Label htmlFor="new-chat-recipient">{t("messages.recipient")}</Label>
                                <Select value={newChatRecipient} items={(candidatesData?.data ?? []).map((entry) => ({ value: entry.user_id, label: entry.display_name }))} onValueChange={(v) => setNewChatRecipient(v ?? "")}>
                                    <SelectTrigger id="new-chat-recipient">
                                        <SelectValue placeholder={t("messages.recipientPlaceholder")} />
                                    </SelectTrigger>
                                    <SelectContent>
                                        {(candidatesData?.data ?? []).map((candidate) => (
                                            <SelectItem key={candidate.user_id} value={candidate.user_id}>
                                                {candidate.display_name}
                                            </SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="new-chat-message">{t("messages.firstMessage")}</Label>
                                <Textarea
                                    id="new-chat-message"
                                    rows={4}
                                    value={newChatContent}
                                    onChange={(event) => setNewChatContent(event.target.value)}
                                    placeholder={t("messages.messagePlaceholder")}
                                />
                            </div>
                            <Button onClick={onCreateChat} disabled={!newChatRecipient || createChatMutation.isPending}>
                                {t("messages.startChat")}
                            </Button>
                        </CardContent>
                    </Card>

                    <Card className="order-1">
                        <CardHeader>
                            <CardTitle>{t("messages.chats")}</CardTitle>
                            <CardDescription>{t("messages.chatsHint")}</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {chats.length === 0 && <p className="text-sm text-muted-foreground">{t("messages.noChats")}</p>}
                            {chats.map((chat) => (
                                <button
                                    key={chat.chat_id}
                                    type="button"
                                    className={`w-full cursor-pointer rounded-lg border px-3 py-2.5 text-left ${
                                        chat.chat_id === activeChatId ? "border-accentDark bg-accentDark/10" : "hover:bg-muted/50"
                                    }`}
                                    onClick={() => setActiveChatId(chat.chat_id)}
                                >
                                    <div className="flex items-center justify-between gap-2">
                                        <p className="font-medium">{chat.other_display_name}</p>
                                        {chat.unread_count > 0 && (
                                            <span className="inline-flex min-w-5 items-center justify-center rounded-full bg-brass px-1.5 text-xs font-semibold text-brass-foreground">
                                                {chat.unread_count > 99 ? "99+" : chat.unread_count}
                                            </span>
                                        )}
                                    </div>
                                    <p className="line-clamp-1 text-xs text-muted-foreground">{chat.last_message || t("messages.noMessageYet")}</p>
                                </button>
                            ))}
                        </CardContent>
                    </Card>

                    <Card className="order-2 lg:row-span-2">
                        <CardHeader>
                            <CardTitle>{t("messages.history")}</CardTitle>
                            <CardDescription>
                                {activeChatId ? t("messages.historyHint") : t("messages.pickChat")}
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-3">
                            <div className="h-[360px] space-y-2 overflow-auto rounded-md border p-3">
                                {activeChatId && messages.length === 0 && (
                                    <p className="text-sm text-muted-foreground">{t("messages.noMessagesInChat")}</p>
                                )}
                                {activeChatId && messages.length > 0 && !reachedStart && (
                                    <Button
                                        variant="ghost"
                                        size="sm"
                                        className="w-full"
                                        disabled={loadingOlder}
                                        onClick={loadOlder}
                                    >
                                        {t("messages.loadOlder")}
                                    </Button>
                                )}
                                {messages.map((message) => {
                                    const isOwn = message.sender_user_id === user.subject;
                                    return (
                                        <div
                                            key={message.id}
                                            className={`max-w-[85%] w-fit rounded-2xl px-4 py-2 ${isOwn ? "ml-auto bg-primary text-primary-foreground" : "bg-muted"}`}
                                        >
                                            <p className={`text-xs ${isOwn ? "text-primary-foreground/80" : "text-muted-foreground"}`}>{message.sender_display_name}</p>
                                            <p>{message.content}</p>
                                            <p className={`text-[11px] ${isOwn ? "text-primary-foreground/80" : "text-muted-foreground"}`}>
                                                {formatDateTime(message.created_at)}
                                            </p>
                                        </div>
                                    );
                                })}
                                <div ref={bottomRef} />
                            </div>
                            <div className="flex gap-2">
                                <Textarea
                                    rows={2}
                                    value={chatContent}
                                    onChange={(event) => setChatContent(event.target.value)}
                                    onKeyDown={(event) => {
                                        // Enter sends, Shift+Enter breaks the line.
                                        if (event.key === "Enter" && !event.shiftKey) {
                                            event.preventDefault();
                                            onSendMessage();
                                        }
                                    }}
                                    placeholder={t("messages.writePlaceholder")}
                                    disabled={!activeChatId}
                                />
                                <Button onClick={onSendMessage} disabled={!activeChatId || postMessageMutation.isPending}>
                                    {t("messages.send")}
                                </Button>
                            </div>
                        </CardContent>
                    </Card>
                </div>
            )}
        </div>
    );
};
