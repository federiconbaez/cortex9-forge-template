package io.github.federiconbaez.forge.domain;

/**
 * Persistence port. Every implementation must pass {@code TicketRepositoryContract}.
 *
 * <p>Failures are {@link DomainException}s: {@code DUPLICATE_ID} on create of an existing id,
 * {@code NOT_FOUND} on get or update of a missing id.
 */
public interface TicketRepository {
  void create(Ticket ticket);

  Ticket get(TicketId id);

  void update(Ticket ticket);
}
