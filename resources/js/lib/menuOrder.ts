import type { MenuItem } from '../types';

/** Where an item sits: under which group (null for the first level). Its position is its place in the list. */
export interface Slot {
    id: number;
    parent_id: number | null;
}

export type Zone = 'before' | 'after' | 'inside';

/** The menu as a flat list in display order: each first-level item followed by the items inside it. */
export function toSlots(items: MenuItem[]): Slot[] {
    const roots = items.filter((item) => item.parent_id === null);

    return roots.flatMap((root) => [
        { id: root.id, parent_id: null },
        ...items.filter((item) => item.parent_id === root.id).map((item) => ({ id: item.id, parent_id: root.id })),
    ]);
}

/**
 * The list after dropping `dragId` on `targetId`, or null if the menu's rules forbid it: two levels only, only groups
 * (items with no route) hold items, and only items with a route go inside a group. A group moves with its items.
 * Mirrors the server's check, which is the one that decides.
 */
export function move(slots: Slot[], items: MenuItem[], dragId: number, targetId: number, zone: Zone): Slot[] | null {
    const byId = new Map(items.map((item) => [item.id, item]));
    const drag = slots.find((slot) => slot.id === dragId);
    const target = slots.find((slot) => slot.id === targetId);
    const dragged = byId.get(dragId);
    const targeted = byId.get(targetId);
    if (!drag || !target || !dragged || !targeted || dragId === targetId) return null;

    const block = slots.filter((slot) => slot.id === dragId || slot.parent_id === dragId);
    if (block.some((slot) => slot.id === targetId)) return null;

    const isGroup = dragged.url === null;
    const rest = slots.filter((slot) => !block.includes(slot));

    let parent: number | null;
    let index: number;
    if (zone === 'inside') {
        if (target.parent_id !== null || targeted.url !== null || isGroup) return null;

        parent = target.id;
        const last = rest
            .map((slot, i) => (slot.id === target.id || slot.parent_id === target.id ? i : -1))
            .filter((i) => i >= 0);
        index = Math.max(...last) + 1;
    } else {
        parent = target.parent_id;
        const at = rest.findIndex((slot) => slot.id === target.id);
        index = zone === 'before' ? at : at + 1;
        if (zone === 'after' && target.parent_id === null) {
            // After a first-level item means after everything inside it.
            while (index < rest.length && rest[index].parent_id === target.id) index++;
        }
    }

    if (parent !== null && isGroup) return null;

    const moved = block.map((slot) => (slot.id === dragId ? { ...slot, parent_id: parent } : slot));
    const next = [...rest.slice(0, index), ...moved, ...rest.slice(index)];

    return next.every((slot, i) => slot.id === slots[i]?.id && slot.parent_id === slots[i]?.parent_id) ? null : next;
}
