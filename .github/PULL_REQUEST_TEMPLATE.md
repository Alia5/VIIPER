## Description
<!-- Describe your changes in detail -->

## Related Issue
<!-- Please link to the issue here if applicable -->
Fixes #

## Motivation and Context
<!-- Why is this change required? What problem does it solve? -->

## How Has This Been Tested?
<!-- Please describe how you tested your changes -->
- [ ] Tested with hardware (specify configuration)
- [ ] Unit tests
- [ ] Code review only

## Type of Change
<!-- What types of changes does your code introduce? Put an `x` in all boxes that apply -->
- [ ] Bug fix (non-breaking change addressing an issue)
- [ ] New feature (non-breaking change adding functionality)
- [ ] Breaking change (fix or feature causing existing functionality to change)
- [ ] Documentation update

## Checklist
<!-- Put an `x` in all the boxes that apply, delete if not applicable (eg, not using LLMs) -->
- [ ] If using LLMs, ensure [the guidlines readging LLM assisted contributions](https://github.com/Alia5/VIIPER/blob/main/docs/contributing/llms.md) are understood and followed
- [ ] I have updated the documentation accordingly
- [ ] I have updated **all** client libraries (if applicable)
- [ ] I have added tests to cover my changes
- [ ] All new and existing tests passed
- [ ] I have made sure my commit messages are changelog compatible  
    - Commit messages that should appear in a **user-facing** changelog contain a simplified [changelog trailer](https://docs.gitlab.com/user/project/changelogs/) (trailer = **last line**!)  
       Simplified, as we only use `feat`, `fix` and `misc`  
        - The commit head and any (optional!) additional body text or trailer are separated by a blank line
        - Examples:  

          ```text
          Fix DS4 Emulation, add metadata handling

              - Fix Gyro-Stutter
              - Fix Triggers

          Changelog(fix)
          ```

          ```text
          DS4 Emulation

          Changelog(feat)
          ```
