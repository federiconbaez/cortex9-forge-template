package io.github.federiconbaez.forge.adapter;

import static org.assertj.core.api.Assertions.assertThat;

import io.github.federiconbaez.forge.adapter.system.SecureRandomSource;
import io.github.federiconbaez.forge.adapter.system.SystemClock;
import io.github.federiconbaez.forge.domain.TicketId;
import java.util.HashSet;
import java.util.Set;
import org.junit.jupiter.api.Test;

class SystemAdaptersTest {
  @Test
  void clockIsAfter2024AndNonDecreasing() {
    SystemClock clock = new SystemClock();
    long a = clock.nowEpochSecond();
    long b = clock.nowEpochSecond();
    assertThat(a).isGreaterThan(1_704_067_200L);
    assertThat(b).isGreaterThanOrEqualTo(a);
  }

  @Test
  void secureRandomProducesDistinctValidIds() {
    SecureRandomSource random = new SecureRandomSource();
    Set<TicketId> ids = new HashSet<>();
    for (int i = 0; i < 100; i++) {
      ids.add(TicketId.next(random));
    }
    assertThat(ids).hasSize(100);
  }
}
