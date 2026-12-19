FROM jenkins/jenkins:lts-jdk17

USER root

COPY init.groovy.d/ /usr/share/jenkins/ref/init.groovy.d/

RUN printf '2.0\n' > /usr/share/jenkins/ref/jenkins.install.UpgradeWizard.state \
    && printf '2.0\n' > /usr/share/jenkins/ref/jenkins.install.InstallUtil.lastExecVersion \
    && chown -R jenkins:jenkins /usr/share/jenkins/ref/init.groovy.d \
       /usr/share/jenkins/ref/jenkins.install.UpgradeWizard.state \
       /usr/share/jenkins/ref/jenkins.install.InstallUtil.lastExecVersion

USER jenkins
