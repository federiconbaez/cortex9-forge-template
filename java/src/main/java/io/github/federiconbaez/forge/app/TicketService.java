package io.github.federiconbaez.forge.app;

import io.github.federiconbaez.forge.domain.Clock;
import io.github.federiconbaez.forge.domain.DomainError;
import io.github.federiconbaez.forge.domain.DomainException;
import io.github.federiconbaez.forge.domain.RandomSource;
import io.github.federiconbaez.forge.domain.Ticket;
import io.github.federiconbaez.forge.domain.TicketId;
import io.github.federiconbaez.forge.domain.TicketRepository;

/** Application service: orchestrates the domain through ports and knows no adapter. */
public final class TicketService {
  /** How often {@link #issue} retries after an id collision. */
  public static final int MAX_ID_ATTEMPTS = 3;

  private final TicketRepository repository;
  private final Clock clock;
  private final RandomSource random;

  public TicketService(TicketRepository repository, Clock clock, RandomSource random) {
    this.repository = repository;
    this.clock = clock;
    this.random = random;
  }

  public Ticket issue(String owner, long ttlSeconds) {
    for (int attempt = 0; attempt < MAX_ID_ATTEMPTS; attempt++) {
      Ticket ticket = Ticket.issue(TicketId.next(random), owner, clock.nowEpochSecond(), ttlSeconds);
      try {
        repository.create(ticket);
        return ticket;
      } catch (DomainException e) {
        if (e.error() != DomainError.DUPLICATE_ID) {
          throw e;
        }
      }
    }
    throw new DomainException(DomainError.DUPLICATE_ID);
  }

  public Ticket redeem(String id) {
    TicketId ticketId = new TicketId(id);
    Ticket redeemed = repository.get(ticketId).redeem(clock.nowEpochSecond());
    repository.update(redeemed);
    return redeemed;
  }

  public Ticket get(String id) {
    return repository.get(new TicketId(id));
  }
}
