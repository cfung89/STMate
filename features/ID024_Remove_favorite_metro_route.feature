@ID024 @SprintB
Feature: Remove favorite metro route
  As an STMate user,
  I would like to remove a metro route from my favorites,
  So that I can manage my list of favorite metro routes

  Scenario: Authorized user removes a favorite metro route (Normal Flow)
    Given user "John" is logged in to STMate
    And user "John" has the following favorite metro routes:
      | route_id | origin   | destination |
      | 1        | Radisson | Jean-Talon  |
    When user "John" removes the favorite metro route with origin "Radisson" and destination "Jean-Talon"
    Then the system succeeds with message "Favorite metro route from Radisson to Jean-Talon removed successfully."
    And the user's favorite metro routes are empty

  Scenario: Authorized user removes a favorite metro route while having other favorite metro routes (Alternate Flow)
    Given user "John" is logged in to STMate
    And user "John" has the following favorite metro routes:
      | route_id | origin   | destination |
      | 1        | Radisson | Jean-Talon  |
      | 2        | Beaubien | Bonaventure |
      | 3        | McGill   | Outremont   |
    When user "John" removes the favorite metro route with origin "Beaubien" and destination "Bonaventure"
    Then the system succeeds with message "Favorite metro route from Beaubien to Bonaventure removed successfully."
    And the remaining favorite metro routes are:
      | route_id | origin   | destination |
      | 1        | Radisson | Jean-Talon  |
      | 3        | McGill   | Outremont   |

  Scenario: Authorized user attempts to remove a metro route that is not in their favorites (Error Flow)
    Given user "John" is logged in to STMate
    And user "John" has the following favorite metro routes:
      | route_id | origin   | destination |
      | 1        | Radisson | Jean-Talon  |
    When user "John" removes the favorite metro route with origin "McGill" and destination "Outremont"
    Then the error "This metro route is not in your favorites." shall be raised
    And the user's favorite metro routes remain unchanged

  Scenario: Authorized user attempts to remove an unknown metro route (Error Flow)
    Given user "John" is logged in to STMate
    When user "John" removes the favorite metro route with origin "WhereAmI" and destination "Nowhere"
    Then the error "Unknown metro route." shall be raised

  Scenario: Unauthorized user attempts to remove a favorite metro route (Error Flow)
    Given user is not logged in to STMate
    When user removes the favorite metro route with origin "Radisson" and destination "Jean-Talon"
    Then the error "Unauthorized request for unauthenticated user." shall be raised
