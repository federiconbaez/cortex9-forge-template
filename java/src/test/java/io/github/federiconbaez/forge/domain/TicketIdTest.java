package io.github.federiconbaez.forge.domain;

import static io.github.federiconbaez.forge.domain.DomainAssertions.assertFailsWith;
import static org.assertj.core.api.Assertions.assertThat;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;

class TicketIdTest {
  @ParameterizedTest
  @ValueSource(strings = {"0000000000000000", "abcdef0123456789", "ffffffffffffffff"})
  void acceptsSixteenLowercaseHexDigits(String s) {
    assertThat(new TicketId(s).value()).isEqualTo(s);
    assertThat(new TicketId(s)).hasToString(s);
  }

  @ParameterizedTest
  @ValueSource(
      strings = {
        "",
        "short",
        "00000000000000000",
        "ABCDEF0123456789",
        "000000000000000g",
        "../../x/00000000",
        "00000000000000/a",
        "0000000000000 00"
      })
  void rejectsEverythingElse(String s) {
    assertFailsWith(DomainError.INVALID_ID, () -> new TicketId(s));
  }

  @ParameterizedTest
  @ValueSource(strings = {"/", ":", "`", "g", "@", "G"})
  void rejectsCharactersJustOutsideTheHexRanges(String c) {
    assertFailsWith(DomainError.INVALID_ID, () -> new TicketId("0".repeat(15) + c));
  }

  @ParameterizedTest
  @ValueSource(strings = {"0", "9", "a", "f"})
  void acceptsTheEdgesOfTheHexRanges(String c) {
    assertThat(new TicketId("0".repeat(15) + c).value()).endsWith(c);
  }

  @Test
  void nextPadsWithZerosAndUsesLowercase() {
    assertThat(TicketId.next(() -> 255L).value()).isEqualTo("00000000000000ff");
    assertThat(TicketId.next(() -> 0L).value()).isEqualTo("0000000000000000");
    assertThat(TicketId.next(() -> -1L).value()).isEqualTo("ffffffffffffffff");
  }
}
