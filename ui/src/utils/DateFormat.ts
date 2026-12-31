import { format, isValid, parseISO } from "date-fns";
import { de } from "date-fns/locale/de";
import { enUS } from "date-fns/locale/en-US";
import type { Locale } from "date-fns";

/** Everything the app actually holds dates in: ISO strings from the API, epoch
 * milliseconds from the offline sync store, and Date objects from form state. */
export type DateInput = string | number | Date | undefined | null;

// One place decides how dates look. Before this module the app mixed three
// styles — date-fns with a hardcoded German locale, toLocaleString("de-DE")
// and bare toLocaleString() — so the same timestamp rendered differently per
// screen and the English UI showed German dates.
export const resolveDateLocale = (language: string): Locale =>
    language?.toLowerCase().startsWith("de") ? de : enUS;

const toDate = (value: DateInput): Date | null => {
    if (value === undefined || value === null || value === "") return null;
    const parsed = typeof value === "string" ? parseISO(value) : new Date(value);
    return isValid(parsed) ? parsed : null;
};

const formatWith = (value: DateInput, language: string, pattern: string): string => {
    const parsed = toDate(value);
    if (!parsed) return "";
    return format(parsed, pattern, { locale: resolveDateLocale(language) });
};

/** Date and time, e.g. "04.03.2026, 16:30" / "03/04/2026, 4:30 PM". */
export const formatDateTime = (value: DateInput, language: string): string =>
    formatWith(value, language, "Pp");

/** Date only, e.g. "04.03.2026" / "03/04/2026". */
export const formatDateOnly = (value: DateInput, language: string): string =>
    formatWith(value, language, "P");

/** Spelled-out date, e.g. "4. März 2026" / "March 4th, 2026". */
export const formatDateLong = (value: DateInput, language: string): string =>
    formatWith(value, language, "PPP");

const isGerman = (language: string) => !!language?.toLowerCase().startsWith("de");

/** The year, but only where leaving it out would be misleading. */
const yearUnlessCurrent = (value: DateInput, now: Date): string => {
    const parsed = toDate(value);
    return parsed && parsed.getFullYear() !== now.getFullYear() ? String(parsed.getFullYear()) : "";
};

/** The pieces of a date for calendar-like layouts; `year` is empty for the current year. */
export const formatDateParts = (value: DateInput, language: string, now = new Date()) => ({
    weekday: formatWith(value, language, "EEEE"),
    weekdayShort: formatWith(value, language, isGerman(language) ? "EEEEEE" : "EEE"),
    day: formatWith(value, language, "d"),
    month: formatWith(value, language, "MMMM"),
    monthShort: formatWith(value, language, "MMM"),
    year: yearUnlessCurrent(value, now),
    time: formatWith(value, language, "p"),
});

/** Compact date for lists, e.g. "Fr 8. Januar, 19:30"; other years are spelled out. */
export const formatDateCompact = (value: DateInput, language: string, now = new Date()): string => {
    const year = yearUnlessCurrent(value, now) && (isGerman(language) ? " yyyy" : ", yyyy");
    return formatWith(value, language, isGerman(language) ? `EEEEEE d. MMMM${year}, p` : `EEE, MMMM d${year}, p`);
};

/** Time span next to a start date: "19:30 – 21:30", or with the end date if it is another day. */
export const formatTimeRange = (start: DateInput, end: DateInput, language: string, now = new Date()): string => {
    const from = formatWith(start, language, "p");
    if (!toDate(end)) return from;
    const sameDay = formatWith(start, language, "P") === formatWith(end, language, "P");
    return `${from} – ${sameDay ? formatWith(end, language, "p") : formatDateCompact(end, language, now)}`;
};
