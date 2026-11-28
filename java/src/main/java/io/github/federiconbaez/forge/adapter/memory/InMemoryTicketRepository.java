package io.github.federiconbaez.forge.adapter.memory;

import io.github.federiconbaez.forge.domain.DomainError;
import io.github.federiconbaez.forge.domain.DomainException;
import io.github.federiconbaez.forge.domain.Ticket;
import io.github.federiconbaez.forge.domain.TicketId;
import io.github.federiconbaez.forge.domain.TicketRepository;
import java.util.HashMap;
import java.util.Map;

/** Fake adapter: a map. Not safe for concurrent use. */
public final class InMemoryTicketRepository implements TicketRepository {
  private final Map<TicketId, Ticket> tickets = new HashMap<>();

  @Override
  public void create(Ticket ticket) {
    if (tickets.putIfAbsent(ticket.id(), ticket) != null) {
      throw new DomainException(DomainError.DUPLICATE_ID);
    }
  }

  @Override
  public Ticket get(TicketId id) {
    Ticket ticket = tickets.get(id);
    if (ticket == null) {
      throw new DomainException(DomainError.NOT_FOUND);
    }
    return ticket;
  }

  @Override
  public void update(Ticket ticket) {
    if (tickets.replace(ticket.id(), ticket) == null) {
      throw new DomainException(DomainError.NOT_FOUND);
    }
  }
}
