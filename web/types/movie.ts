export interface Genre {
  id: number;
  name: string;
}

export interface Movie {
  id: number;
  slug: string;
  title: string;
  overview: string;
  posterUrl: string;
  backdropUrl: string;
  releaseYear: number;
  rating: number;
  genres: Genre[];
}
