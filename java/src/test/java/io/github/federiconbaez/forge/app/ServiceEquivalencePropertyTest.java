package io.github.federiconbaez.forge.app;

import static org.assertj.core.api.Assertions.assertThat;

import io.github.federiconbaez.forge.adapter.file.FileTicketRepository;
import io.github.federiconbaez.forge.adapter.memory.InMemoryTicketRepository;
import io.github.federiconbaez.forge.domain.DomainException;
import io.github.federiconbaez.forge.domain.RandomSource;
import io.github.federiconbaez.forge.domain.TicketRepository;
import io.github.federiconbaez.forge.support.ManualClock;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;
import net.jqwik.api.ForAll;
import net.jqwik.api.Property;
import net.jqwik.api.constraints.Size;

/** Differential property: the service behaves identically on the fake and on the file adapter. */
class ServiceEquivalencePropertyTest {
  private static List<String> run(TicketRepository repo, long seed, List<Integer> ops) {
    ManualClock clock = new ManualClock(5000);
    long[] state = {seed};
    RandomSource random =
        () -> {
          state[0] += 0x9e3779b97f4a7c15L;
          long z = state[0];
          z = (z ^ (z >>> 30)) * 0xbf58476d1ce4e5b9L;
          z = (z ^ (z >>> 27)) * 0x94d049bb133111ebL;
          return z ^ (z >>> 31);
        };
    TicketService service = new TicketService(repo, clock, random);
    List<String> ids = new ArrayList<>();
    List<String> log = new ArrayList<>();
    for (int op : ops) {
      switch (Math.floorMod(op, 3)) {
        case 0 -> {
          try {
            var t = service.issue("ana", Math.floorMod(op, 7) + 1L);
            ids.add(t.id().value());
            log.add("issue:" + t.id());
          } catch (DomainException e) {
            log.add("issue:" + e.error());
          }
        }
        case 1 -> {
          if (!ids.isEmpty()) {
            try {
              service.redeem(ids.get(Math.floorMod(op, ids.size())));
              log.add("redeem:ok");
            } catch (DomainException e) {
              log.add("redeem:" + e.error());
            }
          }
        }
        default -> clock.advance(Math.floorMod(op, 4));
      }
    }
    return log;
  }

  @Property(tries = 60)
  void fakeAndFileAdapterAgree(@ForAll long seed, @ForAll @Size(max = 40) List<Integer> ops)
      throws IOException {
    Path dir = Files.createTempDirectory("forge-prop");
    List<String> fake = run(new InMemoryTicketRepository(), seed, ops);
    List<String> real = run(new FileTicketRepository(dir.resolve("r")), seed, ops);
    assertThat(real).isEqualTo(fake);
  }
}
