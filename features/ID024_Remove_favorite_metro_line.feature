@ID024 @SprintB
Feature: Remove favorite metro line
  As an STMate user,
  I would like to remove a metro line from my favorites,
  So that I can manage my list of favorite metro lines

  Scenario: Authorized user removes a favorite metro line (Normal Flow)
    Given user "John" is logged in to STMate
    And user "John" has the following favorite metro lines:
      | line  |
      | green |
    When user "John" removes the favorite metro line "green"
    Then the system succeeds with message "Favorite metro line green removed successfully."
    And the user's favorite metro lines are empty

  Scenario: Authorized user removes a favorite metro line while having other favorite metro lines (Alternate Flow)
    Given user "John" is logged in to STMate
    And user "John" has the following favorite metro lines:
      | line   |
      | green  |
      | orange |
      | yellow |
    When user "John" removes the favorite metro line "orange"
    Then the system succeeds with message "Favorite metro line orange removed successfully."
    And the remaining favorite metro lines are:
      | line   |
      | green  |
      | yellow |

  Scenario: Authorized user attempts to remove a metro line that is not in their favorites (Error Flow)
    Given user "John" is logged in to STMate
    And user "John" has the following favorite metro lines:
      | line  |
      | green |
    When user "John" removes the favorite metro line "orange"
    Then the error "This metro line is not in your favorites." shall be raised
    And the user's favorite metro lines remain unchanged

  Scenario: Authorized user attempts to remove an unknown metro line (Error Flow)
    Given user "John" is logged in to STMate
    When user "John" removes the favorite metro line "pink"
    Then the error "Unknown metro line." shall be raised

  Scenario: Unauthorized user attempts to remove a favorite metro line (Error Flow)
    Given user is not logged in to STMate
    When user removes the favorite metro line "green"
    Then the error "Unauthorized request for unauthenticated user." shall be raised
