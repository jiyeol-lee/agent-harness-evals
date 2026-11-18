Our release branch needs just the duplicated validation in `orders.Service` cleaned up. Make that a cherry-pickable commit that preserves what `Quote` and `Place` accept, reject and reserve.

Then let checkout pass an optional discount code to `shop order`. SAVE10 takes 10% off the whole order, no code charges the usual total, and an unrecognized nonempty code should reject the order without reserving anything. Keep the cleanup and the promo in separate local commits; don't open a PR.
