package io.github.federiconbaez.forge.domain;

import static org.assertj.core.api.Assertions.assertThatThrownBy;

import org.assertj.core.api.ThrowableAssert.ThrowingCallable;

/** Shared assertion: the call fails with a DomainException carrying the given error. */
public final class DomainAssertions {
  private DomainAssertions() {}

  public static void assertFailsWith(DomainError expected, ThrowingCallable call) {
    assertThatThrownBy(call)
        .isInstanceOfSatisfying(
            DomainException.class, e -> org.assertj.core.api.Assertions.assertThat(e.error()).isEqualTo(expected));
  }
}
