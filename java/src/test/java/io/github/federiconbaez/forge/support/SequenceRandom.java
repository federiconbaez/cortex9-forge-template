package io.github.federiconbaez.forge.support;

import io.github.federiconbaez.forge.domain.RandomSource;

/** Hand-written fake: replays the given values and then repeats the last one. */
public final class SequenceRandom implements RandomSource {
  private final long[] values;
  private int next;

  public SequenceRandom(long... values) {
    this.values = values.clone();
  }

  @Override
  public long nextLong() {
    if (values.length == 0) {
      return 0;
    }
    long v = values[next];
    if (next < values.length - 1) {
      next++;
    }
    return v;
  }
}
