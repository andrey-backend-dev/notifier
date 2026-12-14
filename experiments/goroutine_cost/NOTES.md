Проверка на то, сколько занимает памяти одна горутина и время ее запуска.

n=1000
Goroutines executed: 1001
Duration: 0.42ms (415.79ns per goroutine)
StackInuse: 2.19MB (2.24KB per goroutine)
HeapAlloc: 0.64MB
Goroutines alive: 1

n=100_000
Goroutines executed: 100001
Duration: 53.40ms (534.04ns per goroutine)
StackInuse: 195.59MB (2.00KB per goroutine)
HeapAlloc: 60.98MB
Goroutines alive: 1

n=1_000_000
Goroutines executed: 1000001
Duration: 567.80ms (567.80ns per goroutine)
StackInuse: 1953.66MB (2.00KB per goroutine)
HeapAlloc: 606.34MB
Goroutines alive: 1