package io.github.federiconbaez.forge.domain;

/** Unchecked failure carrying a {@link DomainError} that callers can switch on. */
public final class DomainException extends RuntimeException {
  private static final long serialVersionUID = 1L;

  private final DomainError error;

  public DomainException(DomainError error) {
    super(error.name());
    this.error = error;
  }

  public DomainError error() {
    return error;
  }
}
