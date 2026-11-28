package io.github.federiconbaez.forge.adapter.file;

import io.github.federiconbaez.forge.domain.DomainError;
import io.github.federiconbaez.forge.domain.DomainException;
import io.github.federiconbaez.forge.domain.Ticket;
import io.github.federiconbaez.forge.domain.TicketId;
import io.github.federiconbaez.forge.domain.TicketRepository;
import java.io.IOException;
import java.io.UncheckedIOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.AtomicMoveNotSupportedException;
import java.nio.file.FileAlreadyExistsException;
import java.nio.file.Files;
import java.nio.file.NoSuchFileException;
import java.nio.file.Path;
import java.nio.file.StandardCopyOption;

/**
 * Real adapter: one small text file per ticket. Create is atomic through a hard link and update
 * through an atomic rename. Single writer process; there is no cross-process locking.
 */
public final class FileTicketRepository implements TicketRepository {
  private final Path directory;

  public FileTicketRepository(Path directory) {
    try {
      this.directory = Files.createDirectories(directory);
    } catch (IOException e) {
      throw new UncheckedIOException(e);
    }
  }

  private Path pathOf(TicketId id) {
    return directory.resolve(id.value() + ".ticket");
  }

  private Path writeTemp(Ticket ticket) throws IOException {
    Path temp = Files.createTempFile(directory, ".tmp-", ".part");
    try {
      Files.writeString(temp, TicketCodec.encode(ticket), StandardCharsets.UTF_8);
    } catch (IOException | RuntimeException e) {
      Files.deleteIfExists(temp);
      throw e;
    }
    return temp;
  }

  @Override
  public void create(Ticket ticket) {
    try {
      Path temp = writeTemp(ticket);
      try {
        Files.createLink(pathOf(ticket.id()), temp);
      } catch (FileAlreadyExistsException e) {
        throw new DomainException(DomainError.DUPLICATE_ID);
      } finally {
        Files.deleteIfExists(temp);
      }
    } catch (IOException e) {
      throw new UncheckedIOException(e);
    }
  }

  @Override
  public Ticket get(TicketId id) {
    try {
      Ticket ticket = TicketCodec.decode(Files.readString(pathOf(id), StandardCharsets.UTF_8));
      if (!ticket.id().equals(id)) {
        throw new CorruptTicketException("file holds id " + ticket.id());
      }
      return ticket;
    } catch (NoSuchFileException e) {
      throw new DomainException(DomainError.NOT_FOUND);
    } catch (IOException e) {
      throw new UncheckedIOException(e);
    }
  }

  @Override
  public void update(Ticket ticket) {
    Path target = pathOf(ticket.id());
    if (!Files.exists(target)) {
      throw new DomainException(DomainError.NOT_FOUND);
    }
    try {
      Path temp = writeTemp(ticket);
      try {
        Files.move(temp, target, StandardCopyOption.ATOMIC_MOVE, StandardCopyOption.REPLACE_EXISTING);
      } catch (AtomicMoveNotSupportedException e) {
        Files.deleteIfExists(temp);
        throw new UncheckedIOException(e);
      }
    } catch (IOException e) {
      throw new UncheckedIOException(e);
    }
  }
}
