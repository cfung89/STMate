@ID029 @SprintB
Feature: Plan a transit route
  As a transit rider,
  I want to create and manage custom transit routes between any two stations,
  So that I can easily reference my personal saved routes.

  Background:
    Given the following registered users exist in the STMate system:
      | username | email         | password    |
      | Jane     | jane@mail.com | securePass1 |
    And "Stop E" is a recognized stop in the system

  Scenario: Authorized user successfully creates a custom transit route (Normal Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has no saved transit routes
    When user "Jane" creates a transit route with origin "Stop A" and destination "Stop C"
    Then the system succeeds with message "Transit route from Stop A to Stop C created successfully."
    And the user's saved transit routes are:
      | route_id | origin | destination |
      | 1        | Stop A | Stop C      |

  Scenario: Authorized user successfully creates a custom transit route while having other saved routes (Alternate Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has the following saved transit routes:
      | route_id | origin | destination |
      | 1        | Stop A | Stop C      |
    When user "Jane" creates a transit route with origin "Stop B" and destination "Stop D"
    Then the system succeeds with message "Transit route from Stop B to Stop D created successfully."
    And the user's saved transit routes are:
      | route_id | origin | destination |
      | 1        | Stop A | Stop C      |
      | 2        | Stop B | Stop D      |

  Scenario Outline: Authorized user attempts to create a route with an unrecognized stop (Error Flow)
    Given user "Jane" is logged in to STMate
    When user "Jane" creates a transit route with origin <origin> and destination <destination>
    Then the error <error> shall be raised
    And no new transit route is created

    Examples:
      | origin       | destination | error                                      |
      | Unknown Stop | Stop C      | Invalid route origin Unknown Stop.         |
      | Stop A       | Unknown Stop| Invalid route destination Unknown Stop.    |

  Scenario: Authorized user attempts to create a duplicate route already in their saved routes (Error Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has the following saved transit routes:
      | route_id | origin | destination |
      | 1        | Stop A | Stop C      |
    When user "Jane" creates a transit route with origin "Stop A" and destination "Stop C"
    Then the error "This transit route is already in your saved routes." shall be raised
    And the user's saved transit routes remain unchanged

  Scenario: Authorized user attempts to create a route where destination is the origin (Error Flow)
    Given user "Jane" is logged in to STMate
    When user "Jane" creates a transit route with origin "Stop A" and destination "Stop A"
    Then the error "Origin and destination cannot be the same." shall be raised
    And no new transit route is created

  Scenario Outline: Authorized user attempts to create a route with missing endpoints (Error Flow)
    Given user "Jane" is logged in to STMate
    When user "Jane" creates a transit route with origin <origin> and destination <destination>
    Then the error "Both an origin and a destination are required." shall be raised
    And no new transit route is created

    Examples:
      | origin | destination |
      |        | Stop C      |
      | Stop A |             |
      |        |             |

  Scenario: Unauthenticated user attempts to create a transit route (Error Flow)
    Given user is not logged in to STMate
    When user creates a transit route with origin "Stop A" and destination "Stop C"
    Then the error "Unauthorized request for unauthenticated user." shall be raised
    And no new transit route is created
