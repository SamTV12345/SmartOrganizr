import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import de from "./json/de.json";

const SRC = join(__dirname, "..");

const flatten = (node: object, prefix = ""): string[] =>
    Object.entries(node).flatMap(([key, value]) =>
        typeof value === "object" ? flatten(value, `${prefix}${key}.`) : [`${prefix}${key}`],
    );

const sources = readdirSync(SRC, { recursive: true, encoding: "utf8" })
    .filter((file) => /\.tsx?$/.test(file) && !/\.test\.tsx?$/.test(file) && !file.includes("schema"))
    .map((file) => ({ file, text: readFileSync(join(SRC, file), "utf8") }));

describe("translations used in the code", () => {
    it("all exist", () => {
        const known = new Set(flatten(de).map((key) => key.replace(/_(one|other)$/, "")));
        const missing = sources.flatMap(({ file, text }) =>
            [...text.matchAll(/\bt\(\s*["']([^"'`]+)["']/g)]
                .map((match) => match[1])
                .filter((key) => !known.has(key))
                .map((key) => `${file}: ${key}`),
        );
        expect(missing).toEqual([]);
    });

    it("addresses the user informally throughout", () => {
        const formal = Object.entries(Object.fromEntries(flatten(de).map((key) => [key, key.split(".").reduce<unknown>((o, k) => (o as Record<string, unknown>)[k], de) as string])))
            .filter(([, text]) => /\b(Sie|Ihnen|Ihre?[mnrs]?)\b/.test(text) && !/^Sie sehen/.test(text))
            .map(([key]) => key);
        expect(formal).toEqual([]);
    });

    it("does not leave German sentences in the components", () => {
        const german = sources
            .filter(({ file }) => file.endsWith(".tsx"))
            .flatMap(({ file, text }) =>
                [...text.matchAll(/(?:>|placeholder="|title="|aria-label=")\s*([^<>{}"=;()]*\b(?:nicht|kein|keine|und|oder|hinzufügen|löschen|speichern|wählen|anzeigen)\b[^<>{}"=;()]*)[<"]/gi)].map(
                    (match) => `${file}: ${match[1].trim()}`,
                ),
            );
        expect(german).toEqual([]);
    });
});
