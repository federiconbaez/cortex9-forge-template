package io.github.federiconbaez.forge.domain;

/** Immutable ticket. Operations return a new instance. Times are epoch seconds. */
public record Ticket(
    TicketId id,
    String owner,
    long issuedAt,
    long expiresAt,
    boolean redeemed,
    long redeemedAt) {

  /** Longest time to live: 30 days in seconds. */
  public static final long MAX_TTL_SECONDS = 30L * 24 * 3600;

  private static final int MAX_OWNER_LENGTH = 64;

  /** Validates the inputs and builds a new unredeemed ticket. */
  public static Ticket issue(TicketId id, String owner, long now, long ttlSeconds) {
    validateOwner(owner);
    if (ttlSeconds < 1 || ttlSeconds > MAX_TTL_SECONDS) {
      throw new DomainException(DomainError.INVALID_TTL);
    }
    return new Ticket(id, owner, now, now + ttlSeconds, false, 0);
  }

  private static void validateOwner(String owner) {
    if (owner.isEmpty() || owner.length() > MAX_OWNER_LENGTH || !owner.equals(owner.strip())) {
      throw new DomainException(DomainError.INVALID_OWNER);
    }
    owner
        .codePoints()
        .forEach(
            cp -> {
              if (Character.isISOControl(cp)) {
                throw new DomainException(DomainError.INVALID_OWNER);
              }
            });
  }

  /** True when {@code now} is at or after the expiry instant. */
  public boolean expiredAt(long now) {
    return now >= expiresAt;
  }

  /** Redeems at {@code now}. Already redeemed wins over expired. */
  public Ticket redeem(long now) {
    if (redeemed) {
      throw new DomainException(DomainError.ALREADY_REDEEMED);
    }
    if (expiredAt(now)) {
      throw new DomainException(DomainError.EXPIRED);
    }
    return new Ticket(id, owner, issuedAt, expiresAt, true, now);
  }
}
