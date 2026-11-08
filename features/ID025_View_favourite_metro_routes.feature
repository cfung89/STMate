@ID025 @SprintB
Feature: View transit routes and favorites
  As a registered STMate user,
  I would like to view my route planning history and favorite metro routes,
  So that I can easily reference my past travel logs and favorite destinations.

  Background:
    Given the following registered users exist in the STMate system:
      | username | email         | password    |
      | Jane     | jane@mail.com | securePass1 |

  Scenario: Authorized user views their planned route history (Normal Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has the following route planning history:
      | route_id | origin      | destination  |
      | 1        | Côte-Vertu  | McGill       |
      | 2        | Sherbrooke  | Jean-Drapeau |
    When user "Jane" views their route history
    Then the system succeeds with the following route history list:
      | route_id | origin      | destination  |
      | 1        | Côte-Vertu  | McGill       |
      | 2        | Sherbrooke  | Jean-Drapeau |

  Scenario: Authorized user views a specific historical planned route with full details (Normal Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has the following route planning history:
      | route_id | origin      | destination  |
      | 2        | Sherbrooke  | Jean-Drapeau |
    When user "Jane" views details for historical route ID 2
    Then the system succeeds with the following detailed route breakdown:
      | step | station      | line   | direction                          |
      | 1    | Sherbrooke   | orange | Côte-Vertu                         |
      | 2    | Berri-UQAM   | yellow | Longueuil-Université de Sherbrooke |
      | 3    | Jean-Drapeau | yellow | Longueuil-Université de Sherbrooke |
    And the journey requires 1 transfer

  Scenario: Authorized user views their favorite metro routes (Normal Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has the following favorite metro routes:
      | route_id | origin      | destination  |
      | 1        | Côte-Vertu  | McGill       |
      | 2        | Sherbrooke  | Jean-Drapeau |
    When user "Jane" views their favorite metro routes
    Then the system succeeds with the following favorite routes list:
      | route_id | origin      | destination  |
      | 1        | Côte-Vertu  | McGill       |
      | 2        | Sherbrooke  | Jean-Drapeau |

  Scenario: Authorized user views a specific favorite metro route with full details (Normal Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has the following favorite metro routes:
      | route_id | origin      | destination  |
      | 2        | Sherbrooke  | Jean-Drapeau |
    When user "Jane" views details for favorite route ID 2
    Then the system succeeds with the following detailed route breakdown:
      | step | station      | line   | direction                          |
      | 1    | Sherbrooke   | orange | Côte-Vertu                         |
      | 2    | Berri-UQAM   | yellow | Longueuil-Université de Sherbrooke |
      | 3    | Jean-Drapeau | yellow | Longueuil-Université de Sherbrooke |
    And the journey requires 1 transfer

  Scenario: Authorized user attempts to view a non-existent route ID from history (Error Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has an empty route history
    When user "Jane" views details for historical route ID 999
    Then the error "Route not found." shall be raised

  Scenario: Unauthorized user attempts to view route history (Error Flow)
    Given user is not logged in to STMate
    When user "Jane" views their route history
    Then the error "Unauthorized request for unauthenticated user." shall be raised
