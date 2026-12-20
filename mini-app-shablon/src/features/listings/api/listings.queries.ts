import {
  type InfiniteData,
  keepPreviousData,
  queryOptions,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query'
import type { CloseReason, CreateListingDto, Listing, ListingPage, ListingSearchParams } from '../model/types'
import { listingsApi } from './listings.api'

export const listingsKeys = {
  all: ['listings'] as const,
  lists: () => [...listingsKeys.all, 'list'] as const,
  list: (params: ListingSearchParams) => [...listingsKeys.lists(), params] as const,
  details: () => [...listingsKeys.all, 'detail'] as const,
  detail: (id: string) => [...listingsKeys.details(), id] as const,
  mine: () => [...listingsKeys.all, 'mine'] as const,
}

/** Ro'yxat cache'idan e'lonni topadi — detail sahifa darhol ochiladi. */
function findInLists(queryClient: QueryClient, id: string): Listing | undefined {
  const lists = queryClient.getQueriesData<InfiniteData<ListingPage>>({ queryKey: listingsKeys.lists() })
  for (const [, data] of lists) {
    for (const page of data?.pages ?? []) {
      const hit = page.items.find((item) => item.id === id)
      if (hit) return hit
    }
  }
  return queryClient.getQueryData<Listing[]>(listingsKeys.mine())?.find((item) => item.id === id)
}

export const listingsQueries = {
  detail: (id: string, queryClient?: QueryClient) =>
    queryOptions({
      queryKey: listingsKeys.detail(id),
      queryFn: ({ signal }) => listingsApi.getById(id, signal),
      initialData: queryClient ? () => findInLists(queryClient, id) : undefined,
      // ro'yxatdagi nusxa biroz eski bo'lishi mumkin — fonda yangilanadi
      initialDataUpdatedAt: 0,
    }),
  mine: () =>
    queryOptions({
      queryKey: listingsKeys.mine(),
      queryFn: ({ signal }) => listingsApi.mine(signal),
    }),
}

export function useListingSearch(params: ListingSearchParams) {
  return useInfiniteQuery({
    queryKey: listingsKeys.list(params),
    queryFn: ({ pageParam, signal }) => listingsApi.search(params, pageParam, signal),
    initialPageParam: 1,
    getNextPageParam: (last) => (last.page * last.limit < last.total ? last.page + 1 : undefined),
    placeholderData: keepPreviousData,
    // e'lonlar tez yangilanadi: sahifaga kirganda darhol, ochiq turganda har 20 s (faqat ko'rinib turganda)
    staleTime: 10 * 1000,
    refetchOnMount: 'always',
    refetchInterval: 20 * 1000,
    refetchIntervalInBackground: false,
  })
}

export function useListingQuery(id: string) {
  const queryClient = useQueryClient()
  return useQuery(listingsQueries.detail(id, queryClient))
}

/** Egasi uçun: özining eʼlonini kim kördi / kim boğlandi */
export function useOwnListingAudience(id: string) {
  return useQuery({
    queryKey: [...listingsKeys.all, 'audience', id],
    queryFn: ({ signal }) => listingsApi.audience(id, signal),
    enabled: Boolean(id),
    staleTime: 15_000,
  })
}

export function useMyListingsQuery() {
  return useQuery(listingsQueries.mine())
}

export function useCreateListingMutation() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (dto: CreateListingDto) => listingsApi.create(dto),
    onSuccess: (listing) => {
      queryClient.setQueryData(listingsKeys.detail(listing.id), listing)
      void queryClient.invalidateQueries({ queryKey: listingsKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: listingsKeys.mine() })
    },
  })
}

export function useCloseListingMutation() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, reason }: { id: string; reason: CloseReason }) => listingsApi.close(id, reason),
    onSuccess: (listing) => {
      queryClient.setQueryData(listingsKeys.detail(listing.id), listing)
      void queryClient.invalidateQueries({ queryKey: listingsKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: listingsKeys.mine() })
    },
  })
}

/** Qo'ng'iroq/nusxalash/yozish bosilganda chaqiriladi; xato bo'lsa jim. */
export function useRecordContact() {
  return useMutation({ mutationFn: (id: string) => listingsApi.contact(id).catch(() => undefined) })
}

export function useCounterparts(id: string, enabled: boolean) {
  return useQuery({ queryKey: [...listingsKeys.all, 'counterparts', id], queryFn: () => listingsApi.counterparts(id), enabled })
}

export function useRateUser() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: listingsApi.rate,
    onSuccess: () => qc.invalidateQueries({ queryKey: listingsKeys.all }),
  })
}

export function useReport() {
  return useMutation({ mutationFn: listingsApi.report })
}
