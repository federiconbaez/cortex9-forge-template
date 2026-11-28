package io.github.federiconbaez.forge.domain;

/** Time port: whole seconds since the Unix epoch. */
public interface Clock {
  long nowEpochSecond();
}
