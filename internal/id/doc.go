// Package id generates business IDs such as PDT-7D2K8N, BSK-1KH8E7 and CMD-1F2S8B.
//
// An ID is a prefix, a dash and six characters of the Crockford base32 alphabet
// (digits and capital letters without I, L, O and U), drawn from crypto/rand.
// Six characters give about a billion values, so two draws can collide: the
// database unique index is the real guarantee. A caller that inserts a new ID
// must therefore retry with a fresh one when the insert fails on that unique
// constraint, a few times at most (five is plenty).
package id
