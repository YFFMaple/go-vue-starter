package collection

// IndexBy 索引原切片中的元素，键重复时保留最后一个元素
func IndexBy[T any, K comparable](items []T, key func(T) K) map[K]*T {
	result := make(map[K]*T, len(items))
	for i := range items {
		result[key(items[i])] = &items[i]
	}
	return result
}
