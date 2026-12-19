import hudson.model.User
import hudson.security.FullControlOnceLoggedInAuthorizationStrategy
import hudson.security.HudsonPrivateSecurityRealm
import jenkins.model.Jenkins
import jenkins.model.JenkinsLocationConfiguration

def instance = Jenkins.get()

// Адрес, который Jenkins возвращает в API (url/fullName джоб) и отображает в UI.
// Он должен быть доступен с хоста, где запускаются e2e-тесты и делаются скриншоты.
def location = JenkinsLocationConfiguration.get()
location.setUrl("http://localhost:8080/")
location.save()

if (!(instance.getSecurityRealm() instanceof HudsonPrivateSecurityRealm)) {
    def realm = new HudsonPrivateSecurityRealm(false)
    realm.createAccount("admin", "admin")
    instance.setSecurityRealm(realm)

    def strategy = new FullControlOnceLoggedInAuthorizationStrategy()
    strategy.setAllowAnonymousRead(false)
    instance.setAuthorizationStrategy(strategy)
    instance.save()
    println("[e2e-jenkins] admin user configured")
} else {
    println("[e2e-jenkins] security realm already configured")
}

// Пользователь admin создаётся в HudsonPrivateSecurityRealm, но на всякий случай
// убеждаемся, что он существует (например, при перезапуске с другим realm).
if (User.getById("admin", false) == null) {
    def realm = instance.getSecurityRealm()
    if (realm instanceof HudsonPrivateSecurityRealm) {
        realm.createAccount("admin", "admin")
    }
}
