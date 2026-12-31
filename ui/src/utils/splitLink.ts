/** Takes the first web address out of a text, so it can be shown as a button instead. */
export const splitLink = (value?: string): { text: string; link?: string } => {
    const link = value?.match(/https?:\/\/[^\s<>"]+/)?.[0]
    const text = (link ? value!.replace(link, "") : value ?? "").trim()
    return { text, link }
}
