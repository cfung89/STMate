@ID003 @SprintA
Feature: Query accessibility information per metro station
  As an STMate user with accessibility needs,
  I would like to view the accessibility information of a metro station 
  So that I can know in advance whether the station is suitable for people with accessibility needs and plan my trip accordingly

  Scenario: User requests accessibility information for a station with elevator access and escalator access going up and down (Normal Flow)
    Given user "John" is logged in to STMate
    And station "Berri-UQAM" has elevator access
    And station "Berri-UQAM" has escalator access going up and down
    When the user requests the accessibility information of the station "Berri-UQAM" 
    Then the system succeeds with message "This station has elevator access and escalator access going up and down."

  Scenario: User requests accessibility information for a station with elevator access only (Alternate Flow)
    Given user "John" is logged in to STMate
    And station "Jolicoeur" has elevator access
    And station "Jolicoeur" has no escalator access
    When the user requests the accessibility information of the station "Jolicoeur"
    Then the system succeeds with message "This station has elevator access only."

  Scenario: User requests accessibility information for a station with elevator access and escalator access going up (Alternate Flow)
    Given user "John" is logged in to STMate
    And station "Pie-IX" has elevator access
    And station "Pie-IX" has escalator access going up
    When the user requests the accessibility information of the station "Pie-IX"
    Then the system succeeds with message "This station has elevator access and escalator access going up."

  Scenario: User requests accessibility information for a station with no elevator access and escalator access going up and down (Alternate Flow)
    Given user "John" is logged in to STMate
    And station "Peel" has no elevator access
    And station "Peel" has escalator access going up and down
    When the user requests the accessibility information of the station "Peel"
    Then the system succeeds with message "This station has escalator access going up and down only."

  Scenario: User requests accessibility information for a station with no elevator access and escalator access going up (Alternate Flow)
    Given user "John" is logged in to STMate
    And station "Saint-Laurent" has no elevator access
    And station "Saint-Laurent" has escalator access going up
    When the user requests the accessibility information of the station "Saint-Laurent"
    Then the system succeeds with message "This station has escalator access going up only."

  Scenario: User requests accessibility information for a station with no elevator access and no escalator access (Alternate Flow)
    Given user "John" is logged in to STMate
    And station "Jean-Drapeau" has no escalator access
    And station "Jean-Drapeau" has no elevator access
    When the user requests the accessibility information of the station "Jean-Drapeau"
    Then the system succeeds with message "This station has no elevator access and no escalator access."

  Scenario: User requests accessibility information for a station with unavailable data (Error Flow)
    Given user "John" is logged in to STMate
    And station "Snowdon" has unavailable accessibility data
    When the user requests the accessibility information of the station "Snowdon"
    Then the error "An error has occurred; accessibility information is unavailable for this station." shall be raised

  Scenario: Unauthorized user requests accessibility information for a station (Error Flow)
    Given user is not logged in to STMate
    When user requests the accessibility information of the station "Berri-UQAM"
    Then the error "Unauthorized request for unauthenticated user." shall be raised

  Scenario: User requests accessibility information for an unknown station (Error Flow)
    Given user "John" is logged in to STMate
    And station "Unknown-Station" does not exist
    When the user requests the accessibility information of the station "Unknown-Station"
    Then the error "Station not found." shall be raised
