import { describe, expect, it } from "vitest";
import type { ElementItem } from "@/src/models/ElementItem";
import { addChild, deleteChild, replaceElement, traverseTree } from "./ElementUtils";

const folder = (id: string, elements?: ElementItem[]) => ({ id, name: id, type: "folder", elements }) as unknown as ElementItem;
const note = (id: string, name = id) => ({ id, name, type: "note" }) as unknown as ElementItem;

// "undefined" = not loaded yet, "[]" = really empty. Mixing them up made folders look empty.
describe("folder tree", () => {
    const tree = () => [folder("open", [note("b"), folder("inner")]), folder("closed")];

    it("puts loaded content into a nested folder and leaves the others unloaded", () => {
        expect(traverseTree(folder("inner", [note("x")]), tree())).toEqual([
            folder("open", [note("b"), folder("inner", [note("x")])]),
            folder("closed"),
        ]);
    });

    it("keeps the loaded content when a folder is renamed", () => {
        const renamed = { ...folder("open"), name: "Neu" } as ElementItem;
        expect(replaceElement(renamed, tree())[0]).toEqual({ ...tree()[0], name: "Neu" });
    });

    it("replaces a nested note", () => {
        expect(replaceElement(note("b", "Neu"), tree())[0]).toEqual(folder("open", [note("b", "Neu"), folder("inner")]));
    });

    it("adds sorted into a loaded folder, without duplicates", () => {
        const once = addChild(note("a"), tree(), "open");
        expect(once[0]).toEqual(folder("open", [note("a"), note("b"), folder("inner")]));
        expect(addChild(note("a"), once, "open")).toEqual(once);
    });

    it("does not pretend that an unloaded folder contains only the new element", () => {
        expect(addChild(note("a"), tree(), "closed")[1]).toEqual(folder("closed"));
        expect(addChild(note("a"), tree(), "inner")[0]).toEqual(tree()[0]);
    });

    it("deletes at any depth and keeps unloaded folders unloaded", () => {
        expect(deleteChild("b", tree())).toEqual([folder("open", [folder("inner")]), folder("closed")]);
        expect(deleteChild("closed", tree())).toEqual([tree()[0]]);
    });
});
