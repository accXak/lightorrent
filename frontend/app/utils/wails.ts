export type NonNullArrays<T> = Exclude<T, null> extends (infer U)[]
    ? NonNullArrays<U>[]
    : Exclude<T, null> extends object
    ? { [K in keyof Exclude<T, null>]: NonNullArrays<Exclude<T, null>[K]> }
    : T

export const unwrapWails = async <T>(promise: Promise<T>): Promise<NonNullArrays<T>> => {
    const res = await promise
    return (res === null ? [] : res) as NonNullArrays<T>
}