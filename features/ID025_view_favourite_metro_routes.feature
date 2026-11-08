@ID025 @SprintB
Feature: View favorite metro routes
  As a registered STMate user,
  I would like to view my favorite metro routes
  So that I can see a collection of my favorite metro routes

  Scenario: Authorized user views their favorite metro routes while having at least one favorite metro route (Normal Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has the following favorite metro routes:
      | route_id | origin   | destination |
      | 1        | Radisson | Jean-Talon  |
      | 2        | Beaubien | Bonaventure |
    When user "Jane" views their favorite metro routes
    Then the system succeeds with the following message:
    """
    Favorite Metro Routes:
    Route 1: Radisson to Jean-Talon
    Route 2: Beaubien to Bonaventure
    """

  Scenario: Authorized user views their favorite metro routes while not having any favorite metro route (Alternate Flow)
    Given user "Jane" is logged in to STMate
    And user "Jane" has no favorite metro routes
    When user "Jane" views their favorite metro routes
    Then the system succeeds with message "You have no favorite metro routes."

  Scenario: Unauthorized user attempts to view their favorite metro routes (Error Flow)
    Given user is not logged in to STMate
    When user views their favorite metro routes
    Then the error "Unauthorized request for unauthenticated user." shall be raised
