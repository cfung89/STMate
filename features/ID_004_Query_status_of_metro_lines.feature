@ID004 @SprintA
Feature: Query status of metro lines
  As an STMate user
  I would like to receive the status of a metro line
  So that I can plan my transit route and be aware of any interruptions

  Background:
    Given the current metro lines and statuses are as follows
      | line   | status | cause             | effect     | start | end   |
      | green  | Normal | null              | null       | 10000 | null  |
      | yellow | Delay  | technical problem | no service | 14220 | 23422 |
      | orange | Normal | null              | null       | 10010 | null  |
      | blue   | Delay  | technical problem | no service | 12422 | 12553 |
  
  Scenario: Authorized user queries the status of all metro lines (Normal Flow)
    Given user "John" is logged in to STMate
    When user "John" requests the status for all lines
    Then the following details are returned
      | line   | status | cause             | effect     | start | end   |
      | green  | Normal | null              | null       | 10000 | null  |
      | yellow | Delay  | technical problem | no service | 14220 | 23422 |
      | orange | Normal | null              | null       | 10010 | null  |
      | blue   | Delay  | technical problem | no service | 12422 | 12553 |

  Scenario: Authorized user queries the status of a metro line with normal status (Normal Flow)
    Given user "John" is logged in to STMate
    When user "John" requests the status for the line "green"
    Then the status "Normal" is returned

  Scenario: Authorized user queries the status of a metro line that is delayed (Normal Flow)
    Given user "John" is logged in to STMate
    When user "John" requests the status for the line "yellow"
    Then the following details are returned
      | line   | status | cause             | effect     | start | end   |
      | yellow | Delay  | technical problem | no service | 14220 | 23422 |

  Scenario: Unauthorized user queries the status of all metro lines (Error Flow)
    Given user is not logged in to STMate
    When user requests the status for all lines
    Then the error "Unauthorized request for unauthenticated user." shall be raised

  Scenario: Unauthorized user queries the status of a metro line with normal status (Error Flow)
    Given user is not logged in to STMate
    When user requests the status for the line "orange"
    Then the error "Unauthorized request for unauthenticated user." shall be raised

  Scenario: Unauthorized user queries the status of a metro line that is delayed (Error Flow)
    Given user is not logged in to STMate
    When user requests the status for the line "blue"
    Then the error "Unauthorized request for unauthenticated user." shall be raised

  Scenario: Authorized user queries the status of an unknown metro line (Error Flow)
    Given user "John" is logged in to STMate
    When user "John" requests the status for the line "pink"
    Then the error "Unknown metro line." shall be raised
