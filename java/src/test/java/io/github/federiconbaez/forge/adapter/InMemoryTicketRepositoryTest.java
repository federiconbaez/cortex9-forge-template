package io.github.federiconbaez.forge.adapter;

import io.github.federiconbaez.forge.adapter.memory.InMemoryTicketRepository;
import io.github.federiconbaez.forge.domain.TicketRepository;
import java.nio.file.Path;

class InMemoryTicketRepositoryTest extends TicketRepositoryContract {
  @Override
  protected TicketRepository newRepository(Path scratchDirectory) {
    return new InMemoryTicketRepository();
  }
}
