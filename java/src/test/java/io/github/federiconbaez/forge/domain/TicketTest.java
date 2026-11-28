package io.github.federiconbaez.forge.domain;

import static io.github.federiconbaez.forge.domain.DomainAssertions.assertFailsWith;
import static org.assertj.core.api.Assertions.assertThat;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;

class TicketTest {
  private static final TicketId ID = new TicketId("00000000000000aa");

  @Test
  void issueBuildsAnUnredeemedTicket() {
    Ticket t = Ticket.issue(ID, "ana", 1000, 60);
    assertThat(t).isEqualTo(new Ticket(ID, "ana", 1000, 1060, false, 0));
  }

  @Test
  void ttlBoundsAreInclusive() {
    assertThat(Ticket.issue(ID, "ana", 0, 1).expiresAt()).isEqualTo(1);
    assertThat(Ticket.issue(ID, "ana", 0, Ticket.MAX_TTL_SECONDS).expiresAt())
        .isEqualTo(Ticket.MAX_TTL_SECONDS);
    assertFailsWith(DomainError.INVALID_TTL, () -> Ticket.issue(ID, "ana", 0, 0));
    assertFailsWith(DomainError.INVALID_TTL, () -> Ticket.issue(ID, "ana", 0, -5));
    assertFailsWith(
        DomainError.INVALID_TTL, () -> Ticket.issue(ID, "ana", 0, Ticket.MAX_TTL_SECONDS + 1));
  }

  @Test
  void ownerBoundsAreInclusive() {
    assertThat(Ticket.issue(ID, "x".repeat(64), 0, 1).owner()).hasSize(64);
    assertThat(Ticket.issue(ID, "ana maria", 0, 1).owner()).isEqualTo("ana maria");
    assertFailsWith(DomainError.INVALID_OWNER, () -> Ticket.issue(ID, "x".repeat(65), 0, 1));
  }

  @ParameterizedTest
  @ValueSource(strings = {"", " ana", "ana ", "an\u0000a", "an\na", "an\u007fa"})
  void rejectsInvalidOwners(String owner) {
    assertFailsWith(DomainError.INVALID_OWNER, () -> Ticket.issue(ID, owner, 0, 1));
  }

  @Test
  void ownerValidationRunsBeforeTtlValidation() {
    assertFailsWith(DomainError.INVALID_OWNER, () -> Ticket.issue(ID, "", 0, 0));
  }

  @Test
  void expiryBoundaryIsExclusive() {
    Ticket t = Ticket.issue(ID, "ana", 100, 10);
    assertThat(t.expiredAt(100)).isFalse();
    assertThat(t.expiredAt(109)).isFalse();
    assertThat(t.expiredAt(110)).isTrue();
    assertThat(t.expiredAt(111)).isTrue();
  }

  @Test
  void redeemBeforeExpiryMarksRedeemedAndKeepsTheRest() {
    Ticket t = Ticket.issue(ID, "ana", 100, 10);
    Ticket r = t.redeem(109);
    assertThat(r).isEqualTo(new Ticket(ID, "ana", 100, 110, true, 109));
    assertThat(t.redeemed()).as("redeem must not change the receiver").isFalse();
  }

  @Test
  void redeemAtExpiryFails() {
    Ticket t = Ticket.issue(ID, "ana", 100, 10);
    assertFailsWith(DomainError.EXPIRED, () -> t.redeem(110));
  }

  @Test
  void secondRedeemFailsAndWinsOverExpired() {
    Ticket r = Ticket.issue(ID, "ana", 100, 10).redeem(105);
    assertFailsWith(DomainError.ALREADY_REDEEMED, () -> r.redeem(105));
    assertFailsWith(DomainError.ALREADY_REDEEMED, () -> r.redeem(500));
  }
}
