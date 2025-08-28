package utility

func Assert(condition bool) {
    if !condition {
        panic("assertion failed")
    }
}