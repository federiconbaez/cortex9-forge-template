package io.github.federiconbaez.forge.adapter.system;

import io.github.federiconbaez.forge.domain.Clock;
import java.time.Instant;

/** Production clock: the wall clock. */
public final class SystemClock implements Clock {
  @Override
  public long nowEpochSecond() {
    return Instant.now().getEpochSecond();
  }
}
