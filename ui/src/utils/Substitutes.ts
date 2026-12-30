// Helpers for asking external musicians (Aushilfen) for a club event.

/** Token of the public page `/ui/substitute/:token`, or undefined on any other path. */
export const substituteTokenFromPath = (pathname: string): string | undefined =>
    /^\/ui\/substitute\/([^/]+)\/?$/.exec(pathname)?.[1]

/** The path decides alone: this page must never start a login that would pass the token on. */
export const isSubstitutePath = (pathname: string): boolean => /^\/ui\/substitute(\/|$)/.test(pathname)

/** New requests make sense until the event starts and only while it takes place. */
export const canRequestSubstitute = (event: { startDate: string; cancelled: boolean }, now: number): boolean =>
    !event.cancelled && new Date(event.startDate).getTime() > now

export const substitutePartUrl = (apiURL: string, token: string, partId: string): string =>
    `${apiURL}/public/substitutes/${encodeURIComponent(token)}/parts/${encodeURIComponent(partId)}/pdf`
