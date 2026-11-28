package io.github.federiconbaez.forge.arch;

import static com.tngtech.archunit.core.domain.JavaClass.Predicates.resideInAnyPackage;
import static com.tngtech.archunit.lang.syntax.ArchRuleDefinition.classes;
import static com.tngtech.archunit.lang.syntax.ArchRuleDefinition.noClasses;

import com.tngtech.archunit.core.importer.ImportOption;
import com.tngtech.archunit.junit.AnalyzeClasses;
import com.tngtech.archunit.junit.ArchTest;
import com.tngtech.archunit.lang.ArchRule;

@AnalyzeClasses(
    packages = "io.github.federiconbaez.forge",
    importOptions = ImportOption.DoNotIncludeTests.class)
class ArchitectureTest {
  private static final String DOMAIN = "io.github.federiconbaez.forge.domain..";
  private static final String APP = "io.github.federiconbaez.forge.app..";
  private static final String ADAPTER = "io.github.federiconbaez.forge.adapter..";

  @ArchTest
  static final ArchRule domainDoesNotDependOnOuterLayers =
      noClasses().that().resideInAPackage(DOMAIN).should().dependOnClassesThat().resideInAnyPackage(APP, ADAPTER);

  @ArchTest
  static final ArchRule appDoesNotDependOnAdapters =
      noClasses().that().resideInAPackage(APP).should().dependOnClassesThat().resideInAPackage(ADAPTER);

  @ArchTest
  static final ArchRule domainDoesNoIo =
      noClasses()
          .that()
          .resideInAPackage(DOMAIN)
          .should()
          .dependOnClassesThat()
          .resideInAnyPackage("java.io..", "java.nio..", "java.net..", "java.sql..", "javax.sql..");

  @ArchTest
  static final ArchRule appDoesNoIo =
      noClasses()
          .that()
          .resideInAPackage(APP)
          .should()
          .dependOnClassesThat()
          .resideInAnyPackage("java.io..", "java.nio..", "java.net..", "java.sql..");

  @ArchTest
  static final ArchRule domainAndAppDoNotUseRandomnessOrTimeDirectly =
      noClasses()
          .that()
          .resideInAnyPackage(DOMAIN, APP)
          .should()
          .dependOnClassesThat()
          .resideInAnyPackage("java.util.random..", "java.security..", "java.time..")
          .orShould()
          .dependOnClassesThat()
          .haveFullyQualifiedName("java.util.Random")
          .orShould()
          .dependOnClassesThat()
          .haveFullyQualifiedName("java.util.concurrent.ThreadLocalRandom")
          .orShould()
          .callMethod(System.class, "currentTimeMillis")
          .orShould()
          .callMethod(System.class, "nanoTime");

  @ArchTest
  static final ArchRule domainDoesNotSpawnThreadsOrUseSynchronisation =
      noClasses()
          .that()
          .resideInAPackage(DOMAIN)
          .should()
          .dependOnClassesThat()
          .resideInAnyPackage("java.util.concurrent..");

  @ArchTest
  static final ArchRule portsAreInterfacesInTheDomain =
      classes()
          .that()
          .haveSimpleNameEndingWith("Repository")
          .and()
          .resideInAPackage(DOMAIN)
          .should()
          .beInterfaces();

  @ArchTest
  static final ArchRule adaptersDoNotDependOnEachOther =
      noClasses()
          .that()
          .resideInAPackage("io.github.federiconbaez.forge.adapter.file..")
          .should()
          .dependOnClassesThat(resideInAnyPackage("io.github.federiconbaez.forge.adapter.memory..", "io.github.federiconbaez.forge.adapter.system.."));
}
