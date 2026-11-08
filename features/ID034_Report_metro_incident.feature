@ID034 @SprintB
Feature: Report a metro incident
  As an STMate user,
  I would like to report a metro incident,
  So that the STM team knows about the incident and can remedy the situation

  Background:
    Given the metro network contains the following station-line services:
      | station   | line   | destination_1    | destination_2 |
      | Station A | green  | Honoré-Beaugrand | Angrignon     |
    And the metro network contains the following incident types:
      | IncidentType                                          |
      | Passenger behavior (Aggression / Harassment)          |
      | Consumption (drugs, alcohol, cigarettes)              |
      | Other passenger issues (vandalism, person in distress)|
      | Solicitation or loitering                             |
      | Infrastructure or equipment hazard                    |
      | Other (please specify)                                |
    And user "John" exists in STMate

  Scenario Outline: Authorized user reports a standard metro incident without extra details (Normal Flow)
    Given user "John" is logged in to STMate
    When the user reports the incident "<IncidentType>" for station "<Station>"
    Then the system succeeds with message "The incident was successfully reported."

    Examples:
      | IncidentType                                          | Station   |
      | Passenger behavior (Aggression / Harassment)          | Station A |
      | Consumption (drugs, alcohol, cigarettes)              | Station A |
      | Other passenger issues (Vandalism, person in distress)| Station A |
      | Solicitation or loitering                             | Station A |
      | Infrastructure or equipment hazard                    | Station A |

  Scenario: Authorized user reports a standard incident with optional context details (Normal Flow)
    Given user "John" is logged in to STMate
    When the user reports the incident "Passenger behavior (Aggression / Harassment)" for station "Station A" with the optional message "In the northbound train, middle car"
    Then the system succeeds with message "The incident was successfully reported."

  Scenario: Authorized user reports an "Other" incident with a required custom message (Normal Flow)
    Given user "John" is logged in to STMate
    When the user reports the incident "Other (please specify)" for station "Station A" with the message "Water leaking heavily from the ceiling near the turnstiles"
    Then the system succeeds with message "The incident was successfully reported."

  Scenario: Authorized user tries to report an invalid incident type (Error Flow)
    Given user "John" is logged in to STMate
    When the user reports the incident "Station closed" for station "Station A"
    Then the error "Invalid incident type." shall be raised

  Scenario: Authorized user tries to report an incident at an unknown station (Error Flow)
    Given user "John" is logged in to STMate
    When the user reports the incident "Infrastructure or equipment hazard" for station "Station B"
    Then the error "Unknown station." shall be raised

  Scenario: Unauthorized user tries to report a metro incident (Error Flow)
    Given user "John" is not logged in to STMate
    When the user reports the incident "Infrastructure or equipment hazard" for station "Station A"
    Then the error "Unauthorized request for unauthenticated user." shall be raised
