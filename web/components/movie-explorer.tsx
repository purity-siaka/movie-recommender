"use client";

import {
  ArrowDownWideNarrow,
  ArrowRight,
  Compass,
  Film,
  Heart,
  LoaderCircle,
  Search,
  Sparkles,
  Star,
  X,
} from "lucide-react";
import Image from "next/image";
import { useCallback, useEffect, useMemo, useState } from "react";
import { getGenres, getMovies, getRecommendations } from "@/lib/api";
import type { Genre, Movie } from "@/types/movie";

const filters = ["All films", "Adventure", "Comedy", "Drama", "Mystery", "Romance", "Sci-Fi", "Thriller"];

export function MovieExplorer() {
  const [movies, setMovies] = useState<Movie[]>([]);
  const [recommended, setRecommended] = useState<Movie[]>([]);
  const [genres, setGenres] = useState<Genre[]>([]);
  const [activeGenre, setActiveGenre] = useState("");
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState("rating");
  const [favorites, setFavorites] = useState<number[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const loadCatalog = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      const [catalog, genreList, picks] = await Promise.all([
        getMovies({ q: query.trim(), genre: activeGenre, sort }),
        getGenres(),
        getRecommendations(activeGenre || undefined),
      ]);
      setMovies(catalog);
      setGenres(genreList);
      setRecommended(picks);
    } catch (loadError) {
      setError(
        loadError instanceof Error
          ? loadError.message
          : "We couldn't reach the movie service. Please try again.",
      );
    } finally {
      setLoading(false);
    }
  }, [activeGenre, query, sort]);

  useEffect(() => {
    const timeout = window.setTimeout(() => void loadCatalog(), query ? 250 : 0);
    return () => window.clearTimeout(timeout);
  }, [loadCatalog, query]);

  const featured = useMemo(() => recommended[0] ?? movies[0], [movies, recommended]);
  const availableFilters = useMemo(
    () => filters.filter((filter) => filter === "All films" || genres.some((genre) => genre.name === filter)),
    [genres],
  );

  function toggleFavorite(movieId: number) {
    setFavorites((current) =>
      current.includes(movieId)
        ? current.filter((id) => id !== movieId)
        : [...current, movieId],
    );
  }

  return (
    <main className="min-h-screen overflow-hidden bg-ink text-paper">
      <header className="relative z-10 mx-auto flex max-w-[1440px] items-center justify-between px-5 py-5 sm:px-8 lg:px-14">
        <a href="#" className="flex items-center gap-2.5" aria-label="Mikasa Movies home">
          <Image src="/mikasa-labs-mark.png" alt="" width={49} height={36} className="h-[30px] w-[41px] shrink-0 rounded-sm sm:h-9 sm:w-[49px]" />
          <span className="whitespace-nowrap text-[16px] font-black tracking-[-0.06em] sm:text-[19px]">Mikasa Movies</span>
          <span className="ml-1 hidden border-l border-white/15 pl-3 text-[10px] font-semibold uppercase tracking-[0.2em] text-white/45 sm:block">
            By Mikasa Labs
          </span>
        </a>
        <div className="flex items-center gap-3">
          <a href="#discover" className="hidden text-xs font-medium text-white/65 transition hover:text-white sm:block">
            Discover
          </a>
          <a href="#saved" className="flex items-center gap-2 rounded-full border border-white/15 px-3.5 py-2 text-xs font-semibold transition hover:border-lime/60">
            <Heart size={14} className={favorites.length ? "fill-lime text-lime" : ""} />
            <span>Watchlist</span>
            <span className="text-lime">{favorites.length}</span>
          </a>
          <span className="hidden h-8 w-8 items-center justify-center rounded-full bg-white/10 text-xs font-bold sm:flex">R</span>
        </div>
      </header>

      <section className="hero-grid relative mx-auto flex min-h-[510px] max-w-[1440px] items-center px-5 pb-20 pt-10 sm:min-h-[590px] sm:px-8 lg:min-h-[650px] lg:px-14">
        <div className="relative z-[1] max-w-2xl">
          <div className="mb-6 inline-flex items-center gap-2 rounded-full border border-lime/25 bg-black/20 px-3 py-1.5 text-[10px] font-bold uppercase tracking-[0.19em] text-lime backdrop-blur">
            <Sparkles size={12} /> Your next favorite is waiting
          </div>
          <h1 className="max-w-[680px] text-[clamp(3.6rem,9vw,7.4rem)] font-black leading-[0.88] tracking-[-0.085em]">
            Good films.
            <br />
            <span className="text-lime">Great finds.</span>
          </h1>
          <p className="mt-7 max-w-[420px] text-sm leading-6 text-white/65 sm:text-base sm:leading-7">
            Skip the scrolling spiral. Discover stories worth staying in for, picked for the way you feel tonight.
          </p>
          <div className="mt-8 flex flex-wrap gap-3">
            <a href="#discover" className="inline-flex items-center gap-2.5 rounded-full bg-lime px-5 py-3 text-xs font-bold text-ink transition hover:bg-[#e2ff88]">
              Explore the collection <ArrowRight size={15} />
            </a>
            <a href="#recommendations" className="inline-flex items-center gap-2 rounded-full border border-white/25 bg-black/10 px-5 py-3 text-xs font-semibold text-white transition hover:bg-white/10">
              <Compass size={15} /> Get inspired
            </a>
          </div>
          <div className="mt-10 flex items-center gap-3 text-[11px] text-white/50">
            <span className="flex -space-x-2">
              {["#d4f36a", "#f0a987", "#9d9cf2"].map((color) => (
                <span key={color} className="h-6 w-6 rounded-full border-2 border-ink" style={{ backgroundColor: color }} />
              ))}
            </span>
            A little less searching, a lot more watching
          </div>
        </div>
        <div className="absolute bottom-8 right-8 hidden items-center gap-3 rounded-xl border border-white/10 bg-black/35 px-4 py-3 backdrop-blur-md md:flex lg:right-14">
          <span className="grid h-9 w-9 place-items-center rounded-full bg-lime/15 text-lime"><Star size={16} fill="currentColor" /></span>
          <span><span className="block text-xs font-bold">{featured?.title ?? "Curated for you"}</span><span className="mt-1 block text-[10px] text-white/50">A hand-picked place to start</span></span>
        </div>
      </section>

      <section id="recommendations" className="mx-auto max-w-[1440px] px-5 pt-4 sm:px-8 lg:px-14">
        <div className="mb-5 flex items-end justify-between gap-4">
          <div>
            <p className="mb-2 flex items-center gap-2 text-[10px] font-bold uppercase tracking-[0.2em] text-lime"><Sparkles size={12} /> A good place to start</p>
            <h2 className="text-2xl font-bold tracking-[-0.05em] sm:text-3xl">Tonight&apos;s picks</h2>
          </div>
          <a href="#discover" className="mb-1 flex items-center gap-1.5 text-xs font-semibold text-white/55 transition hover:text-lime">See all <ArrowRight size={14} /></a>
        </div>
        <div className="scrollbar-hide -mx-5 flex snap-x gap-4 overflow-x-auto px-5 pb-4 sm:-mx-8 sm:px-8 lg:-mx-14 lg:px-14">
          {recommended.slice(0, 6).map((movie, index) => (
            <article key={movie.id} className="group relative min-w-[255px] snap-start overflow-hidden rounded-xl border border-white/[0.08] bg-[#191918] sm:min-w-[310px]">
              <div className="relative h-[154px] overflow-hidden">
                <img src={movie.backdropUrl} alt="" className="poster-image h-full w-full object-cover opacity-75" />
                <div className="absolute inset-0 bg-gradient-to-t from-[#191918] via-transparent to-black/5" />
                <span className="absolute left-3 top-3 rounded-full bg-black/45 px-2.5 py-1 text-[9px] font-bold uppercase tracking-wider text-lime backdrop-blur">Pick {String(index + 1).padStart(2, "0")}</span>
                <button onClick={() => toggleFavorite(movie.id)} aria-label={favorites.includes(movie.id) ? `Remove ${movie.title} from watchlist` : `Add ${movie.title} to watchlist`} className="absolute right-3 top-3 grid h-8 w-8 place-items-center rounded-full bg-black/40 text-white backdrop-blur transition hover:bg-lime hover:text-ink">
                  <Heart size={14} className={favorites.includes(movie.id) ? "fill-current" : ""} />
                </button>
              </div>
              <div className="relative -mt-7 px-4 pb-4">
                <div className="mb-2 flex items-center gap-2 text-[10px] text-white/50"><Star size={11} className="fill-lime text-lime" /> <span className="font-bold text-lime">{movie.rating.toFixed(1)}</span><span>·</span><span>{movie.releaseYear}</span></div>
                <h3 className="truncate text-sm font-bold">{movie.title}</h3>
                <p className="mt-1 truncate text-[10px] text-white/45">{movie.genres.map((genre) => genre.name).join(" · ")}</p>
              </div>
            </article>
          ))}
          {!loading && recommended.length === 0 && <p className="py-8 text-sm text-white/50">No picks for this genre yet. Try another category.</p>}
        </div>
      </section>

      <section id="discover" className="mx-auto max-w-[1440px] px-5 pb-20 pt-14 sm:px-8 sm:pt-16 lg:px-14">
        <div className="mb-6 flex flex-col justify-between gap-5 md:flex-row md:items-end">
          <div>
            <p className="mb-2 flex items-center gap-2 text-[10px] font-bold uppercase tracking-[0.2em] text-lime"><Film size={12} /> Made for movie people</p>
            <h2 className="text-2xl font-bold tracking-[-0.05em] sm:text-3xl">Explore the collection</h2>
          </div>
          <label className="flex h-11 w-full items-center gap-2.5 rounded-full border border-white/10 bg-white/[0.04] px-4 transition focus-within:border-lime/60 md:max-w-[285px]">
            <Search size={15} className="shrink-0 text-white/45" />
            <input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Find a film..." className="min-w-0 flex-1 bg-transparent text-xs text-white outline-none placeholder:text-white/35" />
            {query && <button onClick={() => setQuery("")} aria-label="Clear search" className="text-white/45 hover:text-white"><X size={14} /></button>}
          </label>
        </div>

        <div className="scrollbar-hide mb-7 flex gap-2 overflow-x-auto pb-2">
          {availableFilters.map((filter) => {
            const value = filter === "All films" ? "" : filter;
            const active = activeGenre === value;
            return <button key={filter} onClick={() => setActiveGenre(value)} className={`shrink-0 rounded-full border px-4 py-2 text-[11px] font-semibold transition ${active ? "border-lime bg-lime text-ink" : "border-white/10 bg-white/[0.03] text-white/60 hover:border-white/30 hover:text-white"}`}>{filter}</button>;
          })}
          <label className="ml-auto flex shrink-0 items-center gap-2 rounded-full border border-white/10 px-3 text-[10px] text-white/55">
            <ArrowDownWideNarrow size={13} />
            <select value={sort} onChange={(event) => setSort(event.target.value)} aria-label="Sort movies" className="bg-transparent py-2 text-white/70 outline-none [&>option]:bg-ink">
              <option value="rating">Top rated</option>
              <option value="year">Newest</option>
              <option value="title">A to Z</option>
            </select>
          </label>
        </div>

        {error ? (
          <div role="alert" className="rounded-2xl border border-red-300/15 bg-red-300/[0.06] px-5 py-6 text-sm text-red-100/80">
            <p className="font-semibold">The movie service is unavailable.</p>
            <p className="mt-1 text-xs text-red-100/55">{error}</p>
            <button onClick={() => void loadCatalog()} className="mt-4 rounded-full border border-white/15 px-4 py-2 text-xs font-semibold transition hover:border-lime hover:text-lime">Try again</button>
          </div>
        ) : loading ? (
          <div className="flex min-h-48 items-center justify-center gap-2 text-sm text-white/50"><LoaderCircle size={18} className="animate-spin text-lime" /> Finding your next favorite...</div>
        ) : movies.length === 0 ? (
          <div className="rounded-2xl border border-white/10 px-6 py-14 text-center">
            <Search size={22} className="mx-auto text-white/35" />
            <p className="mt-3 font-semibold">No films found</p>
            <p className="mt-1 text-xs text-white/45">Try another search or clear the current genre.</p>
          </div>
        ) : (
          <div className="grid grid-cols-2 gap-x-3 gap-y-7 sm:grid-cols-3 sm:gap-x-5 lg:grid-cols-4 xl:grid-cols-6">
            {movies.map((movie) => (
              <article key={movie.id} className="movie-card group min-w-0">
                <div className="relative aspect-[2/2.75] overflow-hidden rounded-lg bg-white/5">
                  <img src={movie.posterUrl} alt={`${movie.title} artwork`} loading="lazy" className="poster-image h-full w-full object-cover" />
                  <div className="absolute inset-0 bg-gradient-to-t from-black/75 via-transparent to-black/15 opacity-80" />
                  <div className="absolute left-2.5 top-2.5 flex items-center gap-1 rounded-full bg-black/55 px-2 py-1 text-[9px] font-bold backdrop-blur"><Star size={10} className="fill-lime text-lime" />{movie.rating.toFixed(1)}</div>
                  <button onClick={() => toggleFavorite(movie.id)} aria-label={favorites.includes(movie.id) ? `Remove ${movie.title} from watchlist` : `Add ${movie.title} to watchlist`} className="absolute right-2 top-2 grid h-8 w-8 place-items-center rounded-full bg-black/45 text-white/75 backdrop-blur transition hover:bg-lime hover:text-ink">
                    <Heart size={14} className={favorites.includes(movie.id) ? "fill-current text-lime" : ""} />
                  </button>
                  <span className="absolute bottom-2.5 left-2.5 text-[10px] font-medium text-white/80">{movie.releaseYear}</span>
                </div>
                <h3 className="mt-3 truncate text-xs font-bold sm:text-sm">{movie.title}</h3>
                <p className="mt-1 truncate text-[10px] text-white/45">{movie.genres.map((genre) => genre.name).join(" · ")}</p>
              </article>
            ))}
          </div>
        )}
      </section>

      <section id="saved" className="mx-auto max-w-[1440px] px-5 pb-16 sm:px-8 lg:px-14">
        {favorites.length > 0 && (
          <div className="rounded-2xl border border-lime/15 bg-lime/[0.04] p-5 sm:p-7">
            <div className="mb-4 flex items-center gap-2 text-sm font-bold"><Heart size={15} className="fill-lime text-lime" /> Your watchlist <span className="text-xs font-normal text-white/45">({favorites.length})</span></div>
            <div className="flex flex-wrap gap-2">
              {movies.filter((movie) => favorites.includes(movie.id)).map((movie) => <button key={movie.id} onClick={() => toggleFavorite(movie.id)} className="flex items-center gap-2 rounded-full border border-white/10 bg-black/20 px-3 py-2 text-xs text-white/75 transition hover:border-red-300/40"><span>{movie.title}</span><X size={12} className="text-white/40" /></button>)}
              {favorites.some((id) => !movies.some((movie) => movie.id === id)) && <span className="text-xs text-white/50">Some saved films are hidden by the current filters. Choose “All films” to see them.</span>}
            </div>
          </div>
        )}
      </section>

      <footer className="border-t border-white/[0.08]">
        <div className="mx-auto flex max-w-[1440px] flex-col gap-3 px-5 py-7 text-[10px] text-white/40 sm:flex-row sm:items-center sm:justify-between sm:px-8 lg:px-14">
          <a href="#" className="flex items-center gap-2 font-bold tracking-tight text-white/70"><Image src="/mikasa-labs-mark.png" alt="" width={21} height={16} /> Mikasa Movies</a>
          <p>Less scrolling. More stories. A Mikasa Labs original.</p>
          <p>© {new Date().getFullYear()} Mikasa Movies</p>
        </div>
      </footer>
    </main>
  );
}
