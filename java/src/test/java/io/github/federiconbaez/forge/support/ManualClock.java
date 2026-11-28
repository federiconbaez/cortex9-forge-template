package io.github.federiconbaez.forge.support;

import io.github.federiconbaez.forge.domain.Clock;

/** Hand-written fake: time moves only when the test says so. */
public final class ManualClock implements Clock {
  private long now;

  public ManualClock(long start) {
    this.now = start;
  }

  public void advance(long seconds) {
    now += seconds;
  }

  @Override
  public long nowEpochSecond() {
    return now;
  }
}
