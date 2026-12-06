package utils

func Distances[T comparable](from T, neighbours func(T) []T) map[T]int {
	dist := map[T]int{from: 0}
	queue := []T{from}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, next := range neighbours(current) {
			if _, ok := dist[next]; !ok {
				dist[next] = dist[current] + 1
				queue = append(queue, next)
			}
		}
	}
	return dist
}
