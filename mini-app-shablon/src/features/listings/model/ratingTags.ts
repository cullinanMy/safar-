/** Tayyor baho belgilari — backend `entity/rating_tags.go` bilan bir xil. */
export type RatingTag =
  | 'on_time'
  | 'clean_car'
  | 'careful'
  | 'polite'
  | 'fair_price'
  | 'kept_deal'
  | 'late'
  | 'fast_driving'
  | 'dirty_car'
  | 'raised_price'
  | 'rude'
  | 'no_show'
  | 'haggled'

const TAGS: Record<'driver' | 'passenger', { praise: RatingTag[]; complaint: RatingTag[] }> = {
  driver: {
    praise: ['on_time', 'clean_car', 'careful', 'polite', 'fair_price'],
    complaint: ['late', 'fast_driving', 'dirty_car', 'raised_price', 'rude', 'no_show'],
  },
  passenger: {
    praise: ['on_time', 'polite', 'kept_deal'],
    complaint: ['late', 'no_show', 'rude', 'haggled'],
  },
}

/** 4–5 yulduz — maqtov, 1–3 — e'tiroz */
export function tagsFor(role: 'driver' | 'passenger', stars: number): RatingTag[] {
  return stars >= 4 ? TAGS[role].praise : TAGS[role].complaint
}
