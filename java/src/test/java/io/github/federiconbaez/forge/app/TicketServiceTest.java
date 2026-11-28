package io.github.federiconbaez.forge.app;

import static io.github.federiconbaez.forge.domain.DomainAssertions.assertFailsWith;
import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

import io.github.federiconbaez.forge.adapter.memory.InMemoryTicketRepository;
import io.github.federiconbaez.forge.domain.DomainError;
import io.github.federiconbaez.forge.domain.Ticket;
import io.github.federiconbaez.forge.domain.TicketId;
import io.github.federiconbaez.forge.support.FailingRepository;
import io.github.federiconbaez.forge.support.ManualClock;
import io.github.federiconbaez.forge.support.SequenceRandom;
import org.junit.jupiter.api.Test;

class TicketServiceTest {
  private final InMemoryTicketRepository repository = new InMemoryTicketRepository();
  private final ManualClock clock = new ManualClock(1000);

  private TicketService service(long... randoms) {
    return new TicketService(repository, clock, new SequenceRandom(randoms));
  }

  @Test
  void issueStoresTheTicketUsingTheClockAndTheRandomPort() {
    Ticket t = service(0xabc).issue("ana", 60);
    assertThat(t).isEqualTo(new Ticket(new TicketId("0000000000000abc"), "ana", 1000, 1060, false, 0));
    assertThat(repository.get(t.id())).isEqualTo(t);
  }

  @Test
  void issueRejectsInvalidInputWithoutStoring() {
    TicketService s = service(1);
    assertFailsWith(DomainError.INVALID_OWNER, () -> s.issue("", 60));
    assertFailsWith(DomainError.INVALID_TTL, () -> s.issue("ana", 0));
    assertFailsWith(DomainError.NOT_FOUND, () -> repository.get(new TicketId("0000000000000001")));
  }

  @Test
  void issueRetriesOnIdCollisionThenSucceeds() {
    TicketService s = service(7, 7, 8);
    Ticket first = s.issue("ana", 60);
    Ticket second = s.issue("beto", 60);
    assertThat(first.id().value()).isEqualTo("0000000000000007");
    assertThat(second.id().value()).isEqualTo("0000000000000008");
  }

  @Test
  void issueGivesUpAfterMaxAttempts() {
    TicketService s = service(7);
    s.issue("ana", 60);
    assertFailsWith(DomainError.DUPLICATE_ID, () -> s.issue("beto", 60));
  }

  @Test
  void issueDrawsExactlyMaxAttemptsIdsBeforeGivingUp() {
    int[] draws = {0};
    TicketService s =
        new TicketService(
            repository,
            clock,
            () -> {
              draws[0]++;
              return 7L;
            });
    s.issue("ana", 60);
    draws[0] = 0;
    assertFailsWith(DomainError.DUPLICATE_ID, () -> s.issue("beto", 60));
    assertThat(draws[0]).isEqualTo(TicketService.MAX_ID_ATTEMPTS);
  }

  @Test
  void repositoryFailuresArePropagatedAndNotRetried() {
    int[] draws = {0};
    TicketService s =
        new TicketService(
            new FailingRepository(repository),
            clock,
            () -> {
              draws[0]++;
              return 1L;
            });
    assertThatThrownBy(() -> s.issue("ana", 60)).isInstanceOf(IllegalStateException.class);
    assertThat(draws[0]).isEqualTo(1);

    Ticket stored = Ticket.issue(new TicketId("00000000000000aa"), "ana", 1000, 60);
    repository.create(stored);
    TicketService failing = new TicketService(new FailingRepository(repository), clock, () -> 0L);
    assertThatThrownBy(() -> failing.redeem(stored.id().value()))
        .isInstanceOf(IllegalStateException.class);
  }

  @Test
  void redeemLifecycle() {
    TicketService s = service(0x10, 0x20);
    Ticket a = s.issue("ana", 60);
    Ticket b = s.issue("beto", 60);

    clock.advance(30);
    Ticket redeemed = s.redeem(a.id().value());
    assertThat(redeemed.redeemed()).isTrue();
    assertThat(redeemed.redeemedAt()).isEqualTo(1030);
    assertFailsWith(DomainError.ALREADY_REDEEMED, () -> s.redeem(a.id().value()));

    clock.advance(30);
    assertFailsWith(DomainError.EXPIRED, () -> s.redeem(b.id().value()));
    assertThat(s.get(b.id().value()).redeemed()).as("failed redeem changes nothing").isFalse();

    assertFailsWith(DomainError.NOT_FOUND, () -> s.redeem("0000000000000999"));
    assertFailsWith(DomainError.INVALID_ID, () -> s.redeem("../etc"));
    assertFailsWith(DomainError.INVALID_ID, () -> s.get("nope"));
    assertFailsWith(DomainError.NOT_FOUND, () -> s.get("0000000000000999"));
  }
}
