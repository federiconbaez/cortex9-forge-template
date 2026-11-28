package io.github.federiconbaez.forge.adapter.file;

import io.github.federiconbaez.forge.domain.DomainException;
import io.github.federiconbaez.forge.domain.Ticket;
import io.github.federiconbaez.forge.domain.TicketId;

/**
 * Text format, one {@code key=value} per line, exactly these keys in this order. Decoding
 * re-validates with the domain rules so a hand-edited file cannot smuggle in an invalid ticket.
 */
final class TicketCodec {
  private static final String[] KEYS = {
    "id", "owner", "issuedAt", "expiresAt", "redeemed", "redeemedAt"
  };

  private TicketCodec() {}

  static String encode(Ticket t) {
    return "id=" + t.id().value() + "\n"
        + "owner=" + t.owner() + "\n"
        + "issuedAt=" + t.issuedAt() + "\n"
        + "expiresAt=" + t.expiresAt() + "\n"
        + "redeemed=" + t.redeemed() + "\n"
        + "redeemedAt=" + t.redeemedAt() + "\n";
  }

  static Ticket decode(String text) {
    if (!text.endsWith("\n")) {
      throw new CorruptTicketException("missing final newline");
    }
    String[] lines = text.substring(0, text.length() - 1).split("\n", -1);
    if (lines.length != KEYS.length) {
      throw new CorruptTicketException("expected " + KEYS.length + " lines, got " + lines.length);
    }
    String[] values = new String[KEYS.length];
    for (int i = 0; i < KEYS.length; i++) {
      String prefix = KEYS[i] + "=";
      if (!lines[i].startsWith(prefix)) {
        throw new CorruptTicketException("line " + (i + 1) + " must start with " + prefix);
      }
      values[i] = lines[i].substring(prefix.length());
    }
    try {
      long issuedAt = Long.parseLong(values[2]);
      long expiresAt = Long.parseLong(values[3]);
      long redeemedAt = Long.parseLong(values[5]);
      Ticket base = Ticket.issue(new TicketId(values[0]), values[1], issuedAt, expiresAt - issuedAt);
      return withRedemption(base, values[4], redeemedAt);
    } catch (NumberFormatException | DomainException e) {
      throw new CorruptTicketException("invalid field", e);
    }
  }

  private static Ticket withRedemption(Ticket base, String redeemedFlag, long redeemedAt) {
    return switch (redeemedFlag) {
      case "true" -> {
        if (redeemedAt < base.issuedAt()) {
          throw new CorruptTicketException("redeemed before issue");
        }
        yield new Ticket(
            base.id(), base.owner(), base.issuedAt(), base.expiresAt(), true, redeemedAt);
      }
      case "false" -> {
        if (redeemedAt != 0) {
          throw new CorruptTicketException("redeemedAt set on an unredeemed ticket");
        }
        yield base;
      }
      default -> throw new CorruptTicketException("redeemed must be true or false");
    };
  }
}
