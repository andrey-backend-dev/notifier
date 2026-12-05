package notify

func GroupBy[T any, K comparable](list []T, key func(T) K) map[K][]T {
	res := make(map[K][]T, len(list))

	for _, v := range list {
		key := key(v)

		if groupList, found := res[key]; found {
			res[key] = append(groupList, v)
		} else {
			res[key] = []T{v}
		}
	}

	return res
}

func CountBy[T any, K comparable](list []T, key func(T) K) map[K]int {
	res := make(map[K]int, len(list))

	for _, v := range list {
		key := key(v)
		res[key] = res[key] + 1
	}

	return res
}
