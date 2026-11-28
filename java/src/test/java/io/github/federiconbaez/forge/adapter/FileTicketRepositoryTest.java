package io.github.federiconbaez.forge.adapter;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

import io.github.federiconbaez.forge.adapter.file.CorruptTicketException;
import io.github.federiconbaez.forge.adapter.file.FileTicketRepository;
import io.github.federiconbaez.forge.domain.Ticket;
import io.github.federiconbaez.forge.domain.TicketId;
import io.github.federiconbaez.forge.domain.TicketRepository;
import java.io.IOException;
import java.io.UncheckedIOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;
import java.util.stream.Stream;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.MethodSource;

/** Runs the shared contract against the real adapter, then adds file-specific checks. */
class FileTicketRepositoryTest extends TicketRepositoryContract {
  private static final String ID = "00000000000000ee";

  @Override
  protected TicketRepository newRepository(Path scratchDirectory) {
    return new FileTicketRepository(scratchDirectory);
  }

  @Test
  void survivesReopeningTheDirectory() {
    Path dir = tempDir.resolve("reopen");
    Ticket t = Ticket.issue(new TicketId(ID), "ana", 5, 60);
    new FileTicketRepository(dir).create(t);
    assertThat(new FileTicketRepository(dir).get(t.id())).isEqualTo(t);
  }

  @Test
  void leavesNoTempFilesAfterCreateDuplicateAndUpdate() throws IOException {
    Path dir = tempDir.resolve("clean");
    FileTicketRepository repo = new FileTicketRepository(dir);
    Ticket t = Ticket.issue(new TicketId(ID), "ana", 5, 60);
    repo.create(t);
    assertThatThrownBy(() -> repo.create(t)).isInstanceOf(RuntimeException.class);
    repo.update(t.redeem(6));
    try (Stream<Path> files = Files.list(dir)) {
      assertThat(files.map(p -> p.getFileName().toString())).containsExactly(ID + ".ticket");
    }
  }

  static Stream<String> corruptContents() {
    String ok = "id=" + ID + "\nowner=ana\nissuedAt=1\nexpiresAt=9\nredeemed=false\nredeemedAt=0\n";
    return Stream.of(
        "garbage",
        "",
        ok.substring(0, ok.length() - 1),
        ok + "extra=1\n",
        ok.replace("owner=ana\n", ""),
        ok.replace("owner=", "own=").replace("id=", "id="),
        ok.replace("id=" + ID, "id=00000000000000ff"),
        ok.replace("owner=ana", "owner="),
        ok.replace("expiresAt=9", "expiresAt=1"),
        ok.replace("issuedAt=1", "issuedAt=x"),
        ok.replace("redeemed=false", "redeemed=maybe"),
        ok.replace("redeemed=false\nredeemedAt=0", "redeemed=true\nredeemedAt=0"),
        ok.replace("issuedAt=1", "issuedAt=5").replace("expiresAt=9", "expiresAt=10")
            .replace("redeemed=false\nredeemedAt=0", "redeemed=true\nredeemedAt=2"),
        ok.replace("redeemedAt=0", "redeemedAt=3"),
        ok.replace("id=" + ID, "id=zz"));
  }

  @ParameterizedTest
  @MethodSource("corruptContents")
  void corruptFilesAreReportedNotTrusted(String content) throws IOException {
    Path dir = tempDir.resolve("corrupt");
    FileTicketRepository repo = new FileTicketRepository(dir);
    Files.writeString(dir.resolve(ID + ".ticket"), content, StandardCharsets.UTF_8);
    assertThatThrownBy(() -> repo.get(new TicketId(ID))).isInstanceOf(CorruptTicketException.class);
  }

  @Test
  void aRedeemedFileIsDecodedFaithfully() throws IOException {
    Path dir = tempDir.resolve("redeemed");
    FileTicketRepository repo = new FileTicketRepository(dir);
    Files.writeString(
        dir.resolve(ID + ".ticket"),
        "id=" + ID + "\nowner=ana\nissuedAt=5\nexpiresAt=10\nredeemed=true\nredeemedAt=5\n",
        StandardCharsets.UTF_8);
    assertThat(repo.get(new TicketId(ID))).isEqualTo(new Ticket(new TicketId(ID), "ana", 5, 10, true, 5));
  }

  @Test
  void anUnreadableEntryIsAnIoErrorNotNotFound() throws IOException {
    Path dir = tempDir.resolve("unreadable");
    FileTicketRepository repo = new FileTicketRepository(dir);
    Files.createDirectory(dir.resolve(ID + ".ticket"));
    assertThatThrownBy(() -> repo.get(new TicketId(ID))).isInstanceOf(UncheckedIOException.class);
  }

  @Test
  void constructorFailsWhenTheDirectoryIsAFile() throws IOException {
    Path file = Files.createFile(tempDir.resolve("a-file"));
    assertThatThrownBy(() -> new FileTicketRepository(file.resolve("sub")))
        .isInstanceOf(UncheckedIOException.class);
  }

  @Test
  void aFileHoldingAnotherIdIsCorrupt() throws IOException {
    Path dir = tempDir.resolve("swapped");
    FileTicketRepository repo = new FileTicketRepository(dir);
    repo.create(Ticket.issue(new TicketId("00000000000000a1"), "ana", 1, 5));
    Files.move(dir.resolve("00000000000000a1.ticket"), dir.resolve("00000000000000a2.ticket"));
    assertThatThrownBy(() -> repo.get(new TicketId("00000000000000a2")))
        .isInstanceOf(CorruptTicketException.class)
        .hasMessageContaining("00000000000000a1");
    assertThat(List.of(dir.toFile().list())).containsExactly("00000000000000a2.ticket");
  }
}
