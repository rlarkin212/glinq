# Glinq

[![Go Reference](https://pkg.go.dev/badge/github.com/rlarkin212/glinq.svg)](https://pkg.go.dev/github.com/rlarkin212/glinq)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/rlarkin212/glinq)
![GitHub tag (latest by date)](https://img.shields.io/github/v/tag/rlarkin212/glinq)

Go implementation of LINQ using generics.
Call `glinq.ToEnumerable()` to create an `Enumberable` struct.
Functions on the `Enumberable` struct can be chained together.

## Examples

```go
package main

import (
    "fmt"

    "github.com/rlarkin212/glinq"
)

type user struct {
    name string
    age  int
}

func main() {
    users := []user{
        {
            name: "a",
            age:  20,
        },
        {
            name: "b",
            age:  12,
        },
        {
            name: "c",
            age:  5,
        },
        {
            name: "d",
            age:  90,
        },
    }

    userEnumerable := glinq.ToEnumerable(users)

    users1 := []user{
        {
            name: "a",
            age:  20,
        },
        {
            name: "b",
            age:  12,
        },
    }

    userNames := userEnumerable.Select(func(x user) string {
        return x.name
    })
    fmt.Println(userNames.ToSlice())
    //output: [a b c d]

    userAges := userEnumerable.Select(func(x user) int {
        return x.age
    })
    fmt.Println(userAges.ToSlice())
    //output: [20 12 5 90]

    maxAge := userAges.Max()
    fmt.Println(maxAge)
    //output: 90

    minAge := userAges.Min()
    fmt.Println(minAge)
    //output: 5

    ageAverage := userAges.Average()
    fmt.Println(ageAverage)
    //output: 31

    orderByAgeAscending := userEnumerable.OrderBy(func(x user) int {
        return x.age
    })
    fmt.Println(orderByAgeAscending.ToSlice())
    //output: [{c 5} {b 12} {a 20} {d 90}]

    orderByAgeDescending := userEnumerable.OrderByDescending(func(x user) int {
        return x.age
    })
    fmt.Println(orderByAgeDescending.ToSlice())
    //output: [{d 90} {a 20} {b 12} {c 5}]

    intersect := userEnumerable.Intersect(users1)
    fmt.Println(intersect.ToSlice())
    //output: [{a 20} {b 12}]

    orderedByAgeSelectNames := userEnumerable.OrderBy(func(x user) int {
        return x.age
    }).Select(func(u user) string {
        return u.name
    })
    fmt.Println(orderedByAgeSelectNames)
    //output: [c b a d]
}
```
