package io.github.federiconbaez.forge.domain;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

import net.jqwik.api.Arbitraries;
import net.jqwik.api.Arbitrary;
import net.jqwik.api.ForAll;
import net.jqwik.api.Property;
import net.jqwik.api.constraints.LongRange;

class TicketPropertyTest {
  private static final TicketId ID = new TicketId("00000000000000aa");

  @Property
  void aTicketRedeemsExactlyOnceAndOnlyBeforeExpiry(
      @ForAll @LongRange(min = 0, max = 4_000_000_000L) long issued,
      @ForAll @LongRange(min = 1, max = 1000) long ttl,
      @ForAll @LongRange(min = 0, max = 2000) long delta) {
    Ticket t = Ticket.issue(ID, "ana", issued, ttl);
    long now = issued + delta;
    if (now >= t.expiresAt()) {
      assertThatThrownBy(() -> t.redeem(now))
          .isInstanceOfSatisfying(
              DomainException.class, e -> assertThat(e.error()).isEqualTo(DomainError.EXPIRED));
    } else {
      Ticket r = t.redeem(now);
      assertThat(r.redeemed()).isTrue();
      assertThatThrownBy(() -> r.redeem(now))
          .isInstanceOfSatisfying(
              DomainException.class,
              e -> assertThat(e.error()).isEqualTo(DomainError.ALREADY_REDEEMED));
    }
  }

  @Property
  void generatedIdsAlwaysRoundTripThroughTheParser(@ForAll long random) {
    TicketId id = TicketId.next(() -> random);
    assertThat(new TicketId(id.value())).isEqualTo(id);
    assertThat(id.value()).hasSize(16);
  }

  @Property
  void validOwnersAreAcceptedAndKeptVerbatim(@ForAll("owners") String owner) {
    assertThat(Ticket.issue(ID, owner, 0, 1).owner()).isEqualTo(owner);
  }

  @net.jqwik.api.Provide
  Arbitrary<String> owners() {
    return Arbitraries.strings().alpha().numeric().ofMinLength(1).ofMaxLength(64);
  }
}
