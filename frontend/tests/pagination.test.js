import { afterEach, expect, it, vi } from "vitest";
import { listPages } from "../src/services/pageService.js";
import { listTodos } from "../src/services/todoService.js";
import { listSnippets, listDeletedSnippets } from "../src/services/snippetService.js";
import { listDeletedPages, listDeletedCalendarEvents, listDeletedTodos } from "../src/services/trashService.js";

afterEach(() => vi.unstubAllGlobals());

it.each([
  [listPages, "/pages", "&favorite_only=true"],
  [listSnippets, "/snippets", "&q=a+%26+b&language=Go&visibility=private&favorite_only=true"],
  [listTodos, "/todos", ""],
  [listDeletedPages, "/trash/pages", ""],
  [listDeletedTodos, "/trash/todos", ""],
  [listDeletedSnippets, "/trash/snippets", ""],
  [listDeletedCalendarEvents, "/trash/calendar", ""],
])("paginasi %s menjaga filter dan urutan", async (list, path, query) => {
  const fetch = vi.fn()
    .mockResolvedValueOnce(Response.json({ items: [1, 2], total: "3" }))
    .mockResolvedValueOnce(Response.json({ items: [3], total: 3 }));
  vi.stubGlobal("fetch", fetch);
  expect(await list({ q: "a & b", language: "Go", visibility: "private", favoriteOnly: true })).toEqual([1, 2, 3]);
  expect(fetch.mock.calls.map(([url]) => url)).toEqual([0, 2].map(n => path + "?limit=100&offset=" + n + query));
});

it("berhenti jika halaman kosong meski total belum tercapai", async () => {
  const fetch = vi.fn().mockResolvedValueOnce(Response.json({ items: [], total: 10 }));
  vi.stubGlobal("fetch", fetch);
  expect(await listPages()).toEqual([]);
  expect(fetch).toHaveBeenCalledTimes(1);
});
