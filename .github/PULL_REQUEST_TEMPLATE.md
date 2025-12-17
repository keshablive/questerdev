<!-- 
Thank you for contributing to Quester! 

Please fill out this template to help us review your changes efficiently.
-->

## Description

<!-- Describe your changes in detail -->

## Type of Change

<!-- Mark the relevant option with [x] -->

- [ ] 🐛 Bug fix (non-breaking change that fixes an issue)
- [ ] ✨ New feature (non-breaking change that adds functionality)
- [ ] 💥 Breaking change (fix or feature that would cause existing functionality to change)
- [ ] 📚 Documentation update
- [ ] 🔧 Configuration/Infrastructure change
- [ ] ♻️ Refactoring (no functional changes)
- [ ] 🧪 Test improvements

## Module(s) Affected

<!-- Mark all that apply -->

- [ ] IAM (Authentication/Authorization)
- [ ] Quest
- [ ] Gamification
- [ ] LMS
- [ ] Social
- [ ] Streaming
- [ ] Marketplace
- [ ] Messaging
- [ ] Notification
- [ ] Shared/Infrastructure

## Checklist

<!-- Ensure all items are completed before submitting -->

### Code Quality

- [ ] My code follows the project's coding standards
- [ ] I have performed a self-review of my code
- [ ] I have commented my code where necessary
- [ ] I have added/updated types (no `any` in TypeScript)

### Multi-Tenancy

- [ ] All database queries filter by `TenantID`
- [ ] Cross-tenant data access is prevented

### Testing

- [ ] I have added tests that prove my fix/feature works
- [ ] New and existing tests pass locally
- [ ] Test coverage has not decreased

### Documentation

- [ ] I have updated the documentation accordingly
- [ ] I have updated the CHANGELOG.md if needed

### Feedback Loop

- [ ] State changes emit appropriate events
- [ ] Toast notifications are shown for user actions

## Related Issues

<!-- Link any related issues -->

Closes #

## Screenshots/Recordings

<!-- If applicable, add screenshots or recordings to demonstrate the changes -->

## Additional Notes

<!-- Any additional information reviewers should know -->
