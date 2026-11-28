package io.github.federiconbaez.forge.domain;

/** A 16-digit lowercase hexadecimal identifier. */
public record TicketId(String value) {
  private static final int LENGTH = 16;

  public TicketId {
    if (value.length() != LENGTH) {
      throw new DomainException(DomainError.INVALID_ID);
    }
    for (int i = 0; i < value.length(); i++) {
      char c = value.charAt(i);
      boolean digit = c >= '0' && c <= '9';
      boolean lowerHex = c >= 'a' && c <= 'f';
      if (!digit && !lowerHex) {
        throw new DomainException(DomainError.INVALID_ID);
      }
    }
  }

  /** Derives an id from the next value of {@code random}, left-padded with zeros. */
  public static TicketId next(RandomSource random) {
    return new TicketId(String.format("%016x", random.nextLong()));
  }

  @Override
  public String toString() {
    return value;
  }
}
