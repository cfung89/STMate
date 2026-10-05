Feature: User login

As a registered STMate user,
I would like login into the STMate user system,
So that I can access the user utilies of STMate

Background:
    Given new user
        And user is not logged in
        And the following registered users exist in the STMate system:
            |username       |email              |password     |
            |Haze           |haze@osic.net      |iLoveRem123  |
            |Lash           |lash@lash.com      |iHateBebop123|


Scenario: New user successfully logs in with username (Normal Flow)
    When user attemps to login with username "<user_name>" and password "<user_password>"
    And "<user_name>" exists
    And "<user_password>" matches the password for "<user_name>"
    Then success message "<message>" is displayed
        Examples:
            |user_name      |user_password      |message         |
            |Haze           |iLoveRem123        |Login successful|
            |Lash           |iHateBebop123      |Login successful|

Scenario: New user successfully logs in with email (Alternate Flow)
    When user attemps to login with email "<email>" and password "<user_password>"
    And "<email>" exists
    And "<user_password>" matches the password for "<email>"
    Then success message "<message>" is displayed
        Examples:
            |email          |user_password      |message         |
            |haze@osic.net  |iLoveRem123        |Login successful|
            |lash@lash.com  |iHateBebop123      |Login successful|

Scenario: New user attemps to login with a non-registered email (Error Flow)
    When user attemps to login with email "<email>" and password "<user_password>"
    And "<email>" does not exist
    Then error message "<message>" is displayed
        Examples:
            |email              |user_password      |message                                  |
            |celeste@circus.net |girlypop123        |The account email or password is invalid.|

Scenario: New user attemps to login with a non-registered username (Error Flow)
    When user attemps to login with username "<user_name>" and password "<user_password>"
    And "<user_name>" does not exist
    Then error message "<message>" is displayed
        Examples:
            |user_name   |user_password      |message                                     |
            |Celeste     |girlypop123        |The account username or password is invalid.|

Scenario: New user attemps to login with an incorrect password (Error Flow)

Scenario: New user attemps to login with an empty username or email field (Error Flow)

Scenario: New user attemps to login with an empty password field (Error Flow)

