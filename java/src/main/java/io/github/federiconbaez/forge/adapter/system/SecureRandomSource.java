package io.github.federiconbaez.forge.adapter.system;

import io.github.federiconbaez.forge.domain.RandomSource;
import java.security.SecureRandom;

/** Production randomness: the platform CSPRNG. */
public final class SecureRandomSource implements RandomSource {
  private final SecureRandom random = new SecureRandom();

  @Override
  public long nextLong() {
    return random.nextLong();
  }
}
