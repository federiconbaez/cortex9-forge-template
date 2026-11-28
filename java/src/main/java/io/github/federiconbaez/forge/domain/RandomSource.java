package io.github.federiconbaez.forge.domain;

/** Randomness port. Production uses a CSPRNG; tests use a fixed or seeded sequence. */
public interface RandomSource {
  long nextLong();
}
