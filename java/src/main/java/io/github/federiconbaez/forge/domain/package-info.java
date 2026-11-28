/**
 * Pure business rules: tickets issued with a time to live and redeemable exactly once. No I/O, no
 * wall clock and no randomness here: time and randomness arrive through the {@link
 * io.github.federiconbaez.forge.domain.Clock} and {@link
 * io.github.federiconbaez.forge.domain.RandomSource} ports.
 */
@NullMarked
package io.github.federiconbaez.forge.domain;

import org.jspecify.annotations.NullMarked;
