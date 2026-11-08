@ID023 @SprintB
Feature: Add favorite metro route for a user
  As a registered STMate user,
  I would like to favorite a metro route,
  So that I can easily query information about my favorite metro routes

  Scenario: Authorized user adds a favorite metro route (Normal Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has no favorite metro routes
    When user "Jane" adds the favorite metro route with origin "Radisson" and destination "Jean-Talon"
    Then the system succeeds with message "Favorite metro route from Radisson to Jean-Talon added successfully."
    And the updated favorite metro routes are:
      | route_id | origin   | destination |
      | 1        | Radisson | Jean-Talon  |

  Scenario: Authorized user adds a favorite metro route while having other favorite metro routes (Alternate Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has the following favorite metro routes:
      | route_id | origin   | destination |
      | 1        | Radisson | Jean-Talon  |
      | 2        | Beaubien | Bonaventure |
    When user "Jane" adds the favorite metro route with origin "McGill" and destination "Outremont"
    Then the system succeeds with message "Favorite metro route from McGill to Outremont added successfully."
    And the updated favorite metro routes are:
      | route_id | origin   | destination |
      | 1        | Radisson | Jean-Talon  |
      | 2        | Beaubien | Bonaventure |
      | 3        | McGill   | Outremont   |

  Scenario: Authorized user attempts to add a favorite metro route that is already in their favorites (Error Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has the following favorite metro routes:
      | route_id | origin   | destination |
      | 1        | Radisson | Jean-Talon  |
      | 2        | Beaubien | Bonaventure |
    When user "Jane" adds the favorite metro route with origin "Radisson" and destination "Jean-Talon"
    Then the error "This metro route is already in your favorites." shall be raised
    And the user's favorite metro lines remain unchanged

  Scenario: Authorized user attempts to add a favorite metro route with an unknown origin (Error Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has the following favorite metro routes:
      | route_id | origin   | destination |
      | 1        | Radisson | Jean-Talon  |
    When user "Jane" adds the favorite metro route with origin "WhereAmIPlsHelp" and destination "Monk"
    Then the error "Invalid route origin WhereAmIPlsHelp." shall be raised
    And the user's favorite metro lines remain unchanged

  Scenario: Authorized user attempts to add a favorite metro route with an unknown destination (Error Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has the following favorite metro routes:
      | route_id | origin   | destination |
      | 1        | Radisson | Jean-Talon  |
    When user "Jane" adds the favorite metro route with origin "Monk" and destination "ImStillSoLostAhhhh"
    Then the error "Invalid route destination ImStillSoLostAhhhh." shall be raised
    And the user's favorite metro lines remain unchanged
  
  Scenario: Unauthorized user attempts to add a favorite metro route (Error Flow)
    Given user is not logged in to STMate
    When user adds the favorite metro route with origin "Frontenac" and destination "Pie-IX"
    Then the error "Unauthorized request for unauthenticated user." shall be raised
