package utils

func MapSlice[T any, R any](items []T, mapper func(T) R) []R {
    result := make([]R, len(items))
    for i, item := range items {
        result[i] = mapper(item)
    }
    return result
}
