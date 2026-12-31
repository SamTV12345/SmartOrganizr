import {ElementItem, isFolder} from "../models/ElementItem";
import {TreeData} from "../components/Tree";
import {FolderItem} from "@/src/models/Folder";

export const handleNewElements = (event: FolderItem, loadedChildren: ElementItem[])  => {
    return loadedChildren
        .map((element)=>{
            return {
                ...element,
                parent: event
            }
        })
        .sort((a, b) => a.name.localeCompare(b.name))
}

// A folder without `elements` has not been loaded yet; an empty array means that
// it really is empty. Every update below keeps that difference, otherwise a folder
// would look empty although nobody asked the server for its content.
const mapChildren = (node: TreeData, change: (children: TreeData[]) => TreeData[]): TreeData =>
    isFolder(node) && node.elements ? { ...node, elements: change(node.elements) } : node

export const traverseTree = (event: TreeData, nodes: TreeData[]): TreeData[] =>
    nodes.map(node => node.id === event.id ? event : mapChildren(node, children => traverseTree(event, children)))

/** Replaces an edited note or folder; a folder keeps the content that is already loaded. */
export const replaceElement = (event: TreeData, nodes: TreeData[]): TreeData[] =>
    nodes.map(node => {
        if (node.id !== event.id) return mapChildren(node, children => replaceElement(event, children))
        return isFolder(node) && isFolder(event) ? {...event, elements: node.elements} : event
    })

/** Adds an element to its parent. A parent that is not loaded yet fetches it when opened. */
export const addChild = (event: TreeData, nodes: TreeData[], parentId: string|undefined): TreeData[] =>
    nodes.map(node => node.id === parentId
        ? mapChildren(node, children =>
            [...children.filter(child => child.id !== event.id), event].sort((c1, c2) => c1.name.localeCompare(c2.name)))
        : mapChildren(node, children => addChild(event, children, parentId)))

export const deleteTopElements = (keyNum: string, nodes:TreeData[]):TreeData[]=>{
    return nodes.filter(node => node.id !== keyNum)
}

export const deleteChild = (keyNum: string, nodes: ElementItem[]): TreeData[] =>
    nodes.filter(node => node.id !== keyNum).map(node => mapChildren(node, children => deleteChild(keyNum, children)))

export const addAsParent = (event:TreeData,nodes: TreeData[])=>{
    return [...nodes,event].sort((e,e1)=>e.name.localeCompare(e1.name))
}
