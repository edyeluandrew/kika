import Link from "next/link";
import type { MovieSummary } from "@/schemas/movies";

export function MovieCard({ movie }: { movie: MovieSummary }) {
  return (
    <Link href={`/movies/${movie.id}`} className="group block">
      <div className="relative aspect-[2/3] overflow-hidden rounded-md bg-[color:rgba(7,21,28,0.8)]">
        {movie.posterUrl ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={movie.posterUrl}
            alt={movie.title}
            className="h-full w-full object-cover transition duration-500 group-hover:scale-[1.03]"
          />
        ) : (
          <div className="flex h-full items-center justify-center px-3 text-center text-sm text-[var(--sand)]">
            {movie.title}
          </div>
        )}
        {movie.isPlayable ? (
          <span className="absolute left-2 top-2 rounded bg-[var(--teal)] px-2 py-1 text-[10px] font-semibold uppercase tracking-wide text-white">
            Watch here
          </span>
        ) : null}
      </div>
      <div className="mt-3 space-y-1">
        <h3 className="line-clamp-2 text-sm font-semibold text-[var(--paper)] group-hover:text-[var(--amber)]">
          {movie.title}
        </h3>
        <p className="text-xs text-[color:rgba(247,243,236,0.55)]">
          {movie.releaseYear ?? "—"}
          {movie.voteAverage > 0 ? ` · ★ ${movie.voteAverage.toFixed(1)}` : ""}
        </p>
      </div>
    </Link>
  );
}
