import type { Genre, Movie } from "@/types/movie";

const API_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1";

async function request<T>(path: string): Promise<T> {
  const response = await fetch(`${API_URL}${path}`, { cache: "no-store" });
  if (!response.ok) {
    const body = await response.json().catch(() => null);
    throw new Error(body?.error ?? `Movie service returned ${response.status}`);
  }
  return response.json() as Promise<T>;
}

export function getMovies(options: {
  q?: string;
  genre?: string;
  sort?: string;
} = {}): Promise<Movie[]> {
  const params = new URLSearchParams();
  if (options.q) params.set("q", options.q);
  if (options.genre) params.set("genre", options.genre);
  if (options.sort) params.set("sort", options.sort);
  const query = params.size > 0 ? `?${params.toString()}` : "";
  return request<Movie[]>(`/movies${query}`);
}

export function getGenres(): Promise<Genre[]> {
  return request<Genre[]>("/genres");
}

export function getRecommendations(genre?: string): Promise<Movie[]> {
  const query = new URLSearchParams({ limit: "6" });
  if (genre) query.set("genre", genre);
  return request<Movie[]>(`/recommendations?${query.toString()}`);
}
