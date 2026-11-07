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
      | Customer behavior (Agression / Harassment)            | 
      | Solicitation, occupation of premises                  | 
      | Consumption (drugs, alcohol, cigarettes)              |
      | Other customer issues (Vandalism, person in distress) |
      | Safety of our installations                           |
      And user "John" exists in STMate

  Scenario: Authorized user reports a metro incident (Normal Flow)
    Given user "John" is logged in to STMate
    When the user reports the incident <IncidentType> for station <Station>
    Then the system succeeds with message "The incident was successfully reported."

    | IncidentType                                            | Station    | 
    | Customer behavior (Agression / Harassment)              | Station A  |
    | Solicitation, occupation of premises                    | Station A  |
    | Consumption (drugs, alcohol, cigarettes)                | Station A  |
    | Other customer issues (Vandalism, person in distress)   | Station A  |
    | Safety of our installations                             | Station A  |

  Scenario: Unauthorized user tries to report a metro incident (Error Flow)
    Given user "John" is not logged in to STMate
    When the user reports the incident "Safety of our installations" for station "Station A"
    Then the error "Unauthorized request for unauthenticated user." shall be raised

  Scenario: Authorized user tries to report an invalid incident type (Error Flow)
    Given user "John" is logged in to STMate
    When the user reports the incident "Station closed" for station "Station A"
    Then the error "Invalid incident type." shall be raised

  Scenario: Authorized user tries to report an incident at at unknown station (Error Flow)
    Given user "John" is logged in to STMate
    When the user reports the incident "Safety of our installations" for station "Station B"
    Then the error "Unknown station." shall be raised

