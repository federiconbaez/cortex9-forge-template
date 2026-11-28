package io.github.federiconbaez.forge.adapter.file;

/** A stored file could not be decoded into a valid ticket. */
public final class CorruptTicketException extends RuntimeException {
  private static final long serialVersionUID = 1L;

  public CorruptTicketException(String message) {
    super("corrupt ticket file: " + message);
  }

  public CorruptTicketException(String message, Throwable cause) {
    super("corrupt ticket file: " + message, cause);
  }
}
