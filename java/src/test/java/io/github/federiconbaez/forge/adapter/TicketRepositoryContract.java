package io.github.federiconbaez.forge.adapter;

import static io.github.federiconbaez.forge.domain.DomainAssertions.assertFailsWith;
import static org.assertj.core.api.Assertions.assertThat;

import io.github.federiconbaez.forge.domain.DomainError;
import io.github.federiconbaez.forge.domain.Ticket;
import io.github.federiconbaez.forge.domain.TicketId;
import io.github.federiconbaez.forge.domain.TicketRepository;
import java.nio.file.Path;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

/** The contract every TicketRepository must satisfy; subclasses only provide the instance. */
public abstract class TicketRepositoryContract {
  private static final TicketId ID = new TicketId("00000000000000aa");

  @TempDir Path tempDir;
  protected TicketRepository repository;

  protected abstract TicketRepository newRepository(Path scratchDirectory);

  @BeforeEach
  void setUpRepository() {
    repository = newRepository(tempDir.resolve("repo"));
  }

  private static Ticket ticket(TicketId id, String owner) {
    return Ticket.issue(id, owner, 1000, 60);
  }

  @Test
  void createThenGetReturnsTheSameTicket() {
    Ticket t = ticket(ID, "ana");
    repository.create(t);
    assertThat(repository.get(ID)).isEqualTo(t);
  }

  @Test
  void getOfAMissingIdIsNotFound() {
    assertFailsWith(DomainError.NOT_FOUND, () -> repository.get(ID));
  }

  @Test
  void createOfAnExistingIdIsDuplicateAndKeepsTheOriginal() {
    repository.create(ticket(ID, "ana"));
    assertFailsWith(DomainError.DUPLICATE_ID, () -> repository.create(ticket(ID, "beto")));
    assertThat(repository.get(ID).owner()).isEqualTo("ana");
  }

  @Test
  void updateReplacesTheStoredTicket() {
    Ticket t = ticket(ID, "ana");
    repository.create(t);
    Ticket redeemed = t.redeem(1010);
    repository.update(redeemed);
    assertThat(repository.get(ID)).isEqualTo(redeemed);
    assertThat(repository.get(ID).redeemedAt()).isEqualTo(1010);
  }

  @Test
  void updateOfAMissingIdIsNotFoundAndCreatesNothing() {
    assertFailsWith(DomainError.NOT_FOUND, () -> repository.update(ticket(ID, "ana")));
    assertFailsWith(DomainError.NOT_FOUND, () -> repository.get(ID));
  }

  @Test
  void ticketsAreIndependent() {
    Ticket a = ticket(new TicketId("00000000000000a1"), "ana");
    Ticket b = ticket(new TicketId("00000000000000b2"), "beto");
    repository.create(a);
    repository.create(b);
    repository.update(a.redeem(1001));
    assertThat(repository.get(b.id()).redeemed()).isFalse();
  }

  @Test
  void ownersWithSpecialCharactersRoundTrip() {
    Ticket t = ticket(ID, "ana=maria \u00f1and\u00fa \u2603");
    repository.create(t);
    assertThat(repository.get(ID)).isEqualTo(t);
  }
}
