@ID006 @SprintB
Feature: Edit user information in STMate system
  As a registered STMate user
  I would like to change my user account information
  So that my credentials remains accurate and secure

  Background:
    Given the following registered users exist in the STMate system:
      | username | email          | password     |
      | Haze     | haze@osic.net  | iLoveRem123  |
      | Lash     | lash@lash.com  | iHateBebop12 |

  Scenario Outline: Successfully edit account username of a registered, logged in account (Normal Flow)
    Given user <username> is logged in to STMate
    When the user changes the username to <new_username>
    Then the system succeeds with the message <message>
    And the username is updated to <new_username>

    Examples:
      | username | new_username   | message                             |
      | Haze     | HAZE#2         | Username was successfully updated!  |
      | Lash     | metro          | Username was successfully updated!  |

  Scenario Outline: Successfully edit account password of a registered, logged in account (Normal Flow)
    Given user <username> is logged in to STMate
    When the user changes the password to <new_password>
    Then the system succeeds with the message <message>
    And the password is updated to <new_password>

    Examples:
      | username | new_password   | message                             |
      | Haze     | HAZE#2sdfsdf   | Password was successfully updated!  |
      | Lash     | metRo234sdf12@ | Password was successfully updated!  |

  Scenario Outline: Successfully edit account email of a registered, logged in account (Normal Flow)
    Given user <username> is logged in to STMate
    When the user changes the email to <new_email>
    Then the system succeeds with the message <message>
    And the email is updated to <new_email>

    Examples:
      | username | new_email           | message                             |
      | Haze     | newemail@gmail.com  | Email was successfully updated!     |
      | Lash     | lash2@lash.com      | Email was successfully updated!     |

  Scenario Outline: Logged in, registered user tries to update email with invalid email (Error Flow)
    Given user <username> is logged in to STMate
    When the user changes the email to <new_email>
    Then the error <error> shall be raised
    Examples:
      | username      | new_email            | error                                       |
      | Haze          | sakagin@gintama      | Email is not valid, failed to update email. |
      | Haze          | sakagin.gintama      | Email is not valid, failed to update email. |
      | Haze          | sakagin@gintama.edo. | Email is not valid, failed to update email. |
      | Haze          | saka,gin@gintama.edo | Email is not valid, failed to update email. |

  Scenario: Logged in, registered user tries to update email with duplicate email (Error Flow)
    Given user "Haze" is logged in to STMate
    When the user changes the email to "lash@lash.com"
    Then the error "User with this email already exists, failed to update email." shall be raised

  Scenario: Logged in, registered user tries to update username with empty username (Error Flow)
    Given user "Haze" is logged in to STMate
    When user changes the username to ""
    Then the error "Name is required." shall be raised

  Scenario Outline: Logged in, registered user tries to update password with invalid password (Error Flow)
    Given user <username> is logged in to STMate
    When user changes the password to <new_password>
    Then the error <error> shall be raised

    Examples:
      | username    | new_password     | error                                                                                                  |
      | Haze        | iLuvDesserts     | Password must contain at least 1 numerical number, failed to update password.                          |
      | Haze        | iluvdesserts1010 | Password must contain at least 1 capitalized letter, failed to update password.                        |
      | Haze        | 1010101010       | Password must contain at least 1 lowercase letter and 1 capitalized letter, failed to update password. |
      | Haze        | iLuv10           | Password must contain at least 8 characters, failed to update password.                                |

  Scenario: Unauthorized user tries to update username (Error Flow)
    Given user is not logged in to STMate
    When user changes the username to "newUsername"
    Then the error "Unauthorized request for unauthenticated user." shall be raised

  Scenario: Unauthorized user tries to update email (Error Flow)
    Given user is not logged in to STMate
    When user changes the email to "newEmail"
    Then the error "Unauthorized request for unauthenticated user." shall be raised

  Scenario: Unauthorized user tries to update password (Error Flow)
    Given user is not logged in to STMate
    When user changes the password to "newPassword"
    Then the error "Unauthorized request for unauthenticated user." shall be raised
