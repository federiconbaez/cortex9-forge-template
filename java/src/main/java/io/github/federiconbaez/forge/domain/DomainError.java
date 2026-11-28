package io.github.federiconbaez.forge.domain;

/** Every way a domain operation can fail. Mirrors the sentinel errors of the Go module. */
public enum DomainError {
  INVALID_OWNER,
  INVALID_TTL,
  INVALID_ID,
  NOT_FOUND,
  DUPLICATE_ID,
  EXPIRED,
  ALREADY_REDEEMED
}
