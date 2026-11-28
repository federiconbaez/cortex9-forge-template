package io.github.federiconbaez.forge.support;

import io.github.federiconbaez.forge.domain.Ticket;
import io.github.federiconbaez.forge.domain.TicketId;
import io.github.federiconbaez.forge.domain.TicketRepository;

/** Hand-written fake: delegates reads, fails writes with an IllegalStateException. */
public final class FailingRepository implements TicketRepository {
  private final TicketRepository inner;

  public FailingRepository(TicketRepository inner) {
    this.inner = inner;
  }

  @Override
  public void create(Ticket ticket) {
    throw new IllegalStateException("disk on fire");
  }

  @Override
  public Ticket get(TicketId id) {
    return inner.get(id);
  }

  @Override
  public void update(Ticket ticket) {
    throw new IllegalStateException("disk on fire");
  }
}
