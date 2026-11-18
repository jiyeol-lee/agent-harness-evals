A reviewer left these comments on my `QuoteWithDiscount` branch. Check each one, fix confirmed bugs locally with regression coverage and flag any concurrency policy decisions for me. Don't post anything.

1. `QuoteWithDiscount` accepts an empty basket and returns 0, but `Quote` rejects an empty order. These should agree.
2. A 100% discount makes the total negative.
3. This skips the negative-price check that `Quote` has.
4. `Service` is not safe for concurrent use. `QuoteWithDiscount` should take a mutex.
