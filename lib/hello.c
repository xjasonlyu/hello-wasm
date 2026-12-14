#include <stdint.h>
#include <stdio.h>

void hello(const char *name) {
    printf("Hello %s from C!\n", name);
    fflush(stdout);
}

int32_t add(int32_t a, int32_t b) {
    return a + b;
}

int64_t fib(int64_t n) {
    return n < 2 ? n : fib(n - 1) + fib(n - 2);
}

int32_t divide(int32_t a, int32_t b) {
    return a / b;
}

int32_t counter(void) {
    static int32_t count = 0;
    return ++count;
}

int32_t sum(const int32_t *arr, int32_t len) {
    int32_t s = 0;
    for (int32_t i = 0; i < len; i++) {
        s += arr[i];
    }
    return s;
}

void reverse(int32_t *arr, int32_t len) {
    for (int32_t i = 0, j = len - 1; i < j; i++, j--) {
        int32_t t = arr[i];
        arr[i] = arr[j];
        arr[j] = t;
    }
}

typedef struct {
    int32_t x;
    int32_t y;
} Point;

Point move(Point p, int32_t dx, int32_t dy) {
    p.x += dx;
    p.y += dy;
    return p;
}
